// SPDX-License-Identifier: GPL-3.0-or-later
#include <algorithm>
#include <cerrno>
#include <cctype>
#include <cstdint>
#include <fcntl.h>
#include <iomanip>
#include <iostream>
#include <nlohmann/json.hpp>
#include <sstream>
#include <stdexcept>
#include <string>
#include <sys/stat.h>
#include <unistd.h>
#include <zim/archive.h>
#include <zim/error.h>
#include <zim/item.h>
#include <zim/version.h>

using json = nlohmann::json;

struct Failure : std::runtime_error {
    std::string code;
    Failure(std::string category, const std::string& detail)
        : std::runtime_error(detail), code(std::move(category)) {}
};

struct Descriptor {
    int fd;
    explicit Descriptor(const std::string& path)
        : fd(open(path.c_str(), O_RDONLY | O_CLOEXEC | O_NONBLOCK)) {
        if (fd < 0) throw Failure(errno == ENOENT ? "missing-archive" :
            errno == EACCES ? "unreadable-archive" : "source-unavailable", "archive open failed");
    }
    ~Descriptor() { close(fd); }
    Descriptor(const Descriptor&) = delete;
    Descriptor& operator=(const Descriptor&) = delete;
};

struct stat fileStat(int fd, const std::string& path, bool descriptor) {
    struct stat value{};
    if ((descriptor ? fstat(fd, &value) : stat(path.c_str(), &value)) != 0)
        throw Failure("source-unavailable", "archive stat failed");
    if (!S_ISREG(value.st_mode)) throw Failure("unsupported-input", "archive must be a regular seekable file");
    return value;
}

bool consistent(const struct stat& a, const struct stat& b) {
    return a.st_dev == b.st_dev && a.st_ino == b.st_ino && a.st_size == b.st_size &&
        a.st_mtim.tv_sec == b.st_mtim.tv_sec && a.st_mtim.tv_nsec == b.st_mtim.tv_nsec;
}

std::string uuid(const zim::Uuid& id) {
    std::ostringstream out;
    for (unsigned char value : id.data) out << std::hex << std::setw(2) << std::setfill('0') << unsigned(value);
    return out.str();
}

json fingerprint(const zim::Archive& archive, const struct stat& source) {
    return {{"uuid", uuid(archive.getUuid())}, {"length", source.st_size},
        {"checksum", archive.getChecksum()}, {"device", source.st_dev}, {"inode", source.st_ino},
        {"mtimeNs", std::int64_t(source.st_mtim.tv_sec)*1000000000 + source.st_mtim.tv_nsec}};
}

bool sameArchive(const json& a, const json& b) {
    return a.at("uuid") == b.at("uuid") && a.at("length") == b.at("length") &&
        a.at("checksum") == b.at("checksum");
}

json mainEntry(const zim::Archive& archive) {
    try {
        auto entry = archive.getMainEntry();
        unsigned hops = 0;
        while (entry.isRedirect()) {
            if (hops++ == 16) return {{"status", "redirect-limit"}};
            entry = entry.getRedirectEntry();
        }
        auto item = entry.getItem();
        auto mime = item.getMimetype();
        mime = mime.substr(0, mime.find(';'));
        std::transform(mime.begin(), mime.end(), mime.begin(), [](unsigned char c) { return std::tolower(c); });
        if (mime != "text/html" && mime != "application/xhtml+xml") return {{"status", "non-html"}};
        item.getData(0, std::min<zim::size_type>(item.getSize(), 4096));
        return {{"status", "usable"}, {"path", entry.getPath()}};
    } catch (const zim::EntryNotFound& e) {
        std::cerr << "main-entry missing: " << e.what() << '\n';
        return {{"status", "missing"}};
    } catch (const std::exception& e) {
        std::cerr << "main-entry unreadable: " << e.what() << '\n';
        return {{"status", "unreadable"}};
    }
}

json execute(const json& request) {
    const auto operation = request.at("operation").get<std::string>();
    if (request.at("version") != 1 || (operation != "probe" && operation != "list"))
        throw Failure("invalid-request", "unsupported protocol or operation");
    if (operation == "list" && (!request.contains("expected") || request["expected"].is_null()))
        throw Failure("invalid-request", "listing requires an expected fingerprint");
    const auto path = request.at("path").get<std::string>();
    if (path.empty() || path.find('\0') != std::string::npos)
        throw Failure("invalid-request", "invalid source path");
    Descriptor fd(path);
    const auto before = fileStat(fd.fd, path, true);
    if (!consistent(before, fileStat(fd.fd, path, false)))
        throw Failure("source-changed", "descriptor/path mismatch");
    if (lseek(fd.fd, 0, SEEK_CUR) < 0) throw Failure("unsupported-input", "archive is not seekable");
    zim::Archive archive(fd.fd, zim::OpenConfig().preloadXapianDb(false).preloadDirentRanges(0));
    if (archive.isMultiPart() || archive.getFilesize() != static_cast<std::uint64_t>(before.st_size))
        throw Failure("unsupported-input", "archive must be one complete file");
    const auto observed = fingerprint(archive, before);
    if (request.contains("expected") && !request["expected"].is_null() && !sameArchive(observed, request["expected"]))
        throw Failure("replacement-required", "archive fingerprint changed");
    try {
        auto title = archive.getMetadataItem("Title");
        title.getData(0, std::min<zim::size_type>(title.getSize(), 4096));
    } catch (const zim::EntryNotFound&) {
        // Optional metadata absence does not invalidate the archive.
    }
    std::uint64_t begin = 0;
    std::uint64_t end = archive.getAllEntryCount();
    if (archive.hasNewNamespaceScheme()) {
        const std::uint64_t count = archive.getEntryCount();
        if (count) begin = archive.iterByPath().begin()->getIndex();
        end = begin + count;
    }
    json result = {{"version", 1}, {"fingerprint", observed}, {"begin", begin}, {"end", end}};
    if (operation == "probe") {
        result["main"] = mainEntry(archive);
    } else {
        const auto startValue = request.value("start", json(begin));
        if (!startValue.is_number_unsigned()) throw Failure("invalid-cursor", "raw index must be unsigned");
        std::uint64_t next = startValue.get<std::uint64_t>();
        if (next < begin || next > end || next > UINT32_MAX)
            throw Failure("invalid-cursor", "raw index is outside content range");
        json rows = json::array();
        unsigned scanned = 0;
        while (next < end && scanned++ < 200 && rows.size() < 50) {
            const auto index = next++;
            json row = {{"path", ""}, {"title", ""}, {"mime", ""}};
            try {
                auto entry = archive.getEntryByPath(static_cast<zim::entry_index_type>(index));
                const auto path = entry.getPath();
                if (!archive.hasNewNamespaceScheme() &&
                    (path.size() < 2 || path[1] != '/' || std::string("AIJ-").find(path[0]) == std::string::npos))
                    continue;
                row["path"] = path;
                row["title"] = entry.getTitle();
                unsigned hops = 0;
                while (entry.isRedirect()) {
                    if (hops++ == 16) throw Failure("redirect-limit", "entry redirect limit exceeded");
                    entry = entry.getRedirectEntry();
                }
                row["mime"] = entry.getItem().getMimetype();
            } catch (const Failure& e) {
                row["error"] = e.code;
                std::cerr << "listing row " << index << ": " << e.what() << '\n';
            } catch (const std::exception& e) {
                row["error"] = "unreadable";
                if (row["title"] == "") row["title"] = "Entry index " + std::to_string(index);
                std::cerr << "listing row " << index << " unreadable: " << e.what() << '\n';
            }
            rows.push_back(row);
        }
        result["rows"] = rows;
        result["next"] = next;
        result["hasMore"] = next < end;
    }
    if (!consistent(before, fileStat(fd.fd, path, true)) ||
        !consistent(before, fileStat(fd.fd, path, false)) ||
        !sameArchive(observed, fingerprint(archive, before)))
        throw Failure("source-changed", "source changed during probe");
    return result;
}

int main(int argc, char** argv) {
    if (argc == 2 && std::string(argv[1]) == "--version") {
        std::cout << "zimweb-archive protocol 1\n";
        zim::printVersions(std::cout);
        return 0;
    }
    try {
        std::string input;
        char c;
        while (std::cin.get(c)) {
            if (input.size() == 1024*1024) throw Failure("invalid-request", "request exceeds 1 MiB");
            input.push_back(c);
        }
        auto result = execute(json::parse(input)).dump();
        if (result.size() > 1024*1024) throw Failure("output-limit", "response exceeds 1 MiB");
        std::cout << result << '\n';
        return 0;
    } catch (const Failure& e) {
        std::cerr << e.code << ": " << e.what() << '\n';
        std::cout << json({{"version", 1}, {"error", e.code}}).dump() << '\n';
    } catch (const json::exception& e) {
        std::cerr << "invalid-request: " << e.what() << '\n';
        std::cout << "{\"version\":1,\"error\":\"invalid-request\"}\n";
    } catch (const std::exception& e) {
        std::cerr << "invalid-archive: " << e.what() << '\n';
        std::cout << "{\"version\":1,\"error\":\"invalid-archive\"}\n";
    }
    return 1;
}

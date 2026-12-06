// SPDX-License-Identifier: GPL-3.0-or-later
#include <filesystem>
#include <fstream>
#include <iostream>
#include <memory>
#include <cstdint>
#include <stdexcept>
#include <string>
#include <vector>
#include <zim/archive.h>
#include <zim/item.h>
#include <zim/writer/creator.h>
#include <zim/writer/item.h>

namespace fs = std::filesystem;

std::string read(const fs::path& path) {
    std::ifstream in(path, std::ios::binary);
    if (!in) throw std::runtime_error("cannot read fixture source " + path.string());
    return {std::istreambuf_iterator<char>(in), std::istreambuf_iterator<char>()};
}

void create(const fs::path& out, const fs::path& source, const std::string& variant) {
    zim::writer::Creator c;
    c.configIndexing(false, "").configNbWorkers(1).configClusterSize(4096);
    if (variant == "unreadable-main") c.configCompression(zim::Compression::None);
    c.startZimCreation(out.string());
    c.addMetadata("Title", "Original fixture");
    c.addMetadata("Name", "original-fixture");
    c.addMetadata("Language", "eng");
    c.addMetadata("Date", "2026-12-05");
    auto add = [&](const std::string& path, const std::string& mime,
                   const std::string& bytes, const std::string& title = "") {
        c.addItem(zim::writer::StringItem::create(path, mime, title,
            zim::writer::Hints{}, bytes));
    };
    if (variant != "empty") {
        add("page.html", "text/html", "<!doctype html><title>Original page</title>"
            "<link rel=\"stylesheet\" href=\"assets/style.css\">"
            "<img src=\"/assets/image.svg\"><h1 id=\"section\">Original text</h1>"
            "<a href=\"page.html#section\">Section</a>"
            "<a href=\"book.epub\">Download</a><a href=\"unknown.bin\">Binary</a>",
            "<script>alert(1)</script> & original");
        std::string home = "<!doctype html><title>Original navigation</title>"
            "<a href=\"page.html\">Read</a><a href=\"book.epub\">Download</a>";
        if (variant == "unreadable-main") home.resize(65536, ' ');
        add("Home", "text/html", home);
        add("assets/style.css", "text/css", "h1 { color: navy; }");
        add("assets/image.svg", "image/svg+xml", "<svg xmlns=\"http://www.w3.org/2000/svg\"/>");
        add("book.epub", "application/epub+zip", read(source / "book.epub"));
        add("unknown.bin", "application/octet-stream", read(source / "unknown.bin"));
        for (const auto& path : {"healthz", "search", "_dl", "content", "status", "space name.txt", "percent%name.txt"}) {
            add(path, "text/plain", std::string("entry: ") + path);
        }
        add(u8"\u03b1.txt", "text/plain", "Unicode address");
        c.addRedirection("redirect", "Redirect", "page.html");
        c.addRedirection("loop-a", "Loop A", "loop-b");
        c.addRedirection("loop-b", "Loop B", "loop-a");
        for (int i = 0; i < 55; ++i) {
            add("pages/" + std::to_string(i) + ".html", "text/html", "<p>Original sample page " + std::to_string(i) + "</p>");
        }
        if (variant == "main" || variant == "unreadable-main") c.setMainPath("Home");
        if (variant == "non-html") c.setMainPath("unknown.bin");
        if (variant == "looping-main") c.setMainPath("loop-a");
    }
    c.finishZimCreation();
}

void legacy(const fs::path& out, bool filtered = false) {
    struct Row { char ns; std::string path, title, data; unsigned mime; };
    std::vector<Row> rows = {
        {'-', "style.css", "Style", "body{color:navy}", 1},
        {'A', "page.html", "Legacy page", "<p>Original legacy page</p>", 0},
        {'I', "image.svg", "Image", "<svg/>", 2},
        {'J', "script.js", "Script", "const original=1;", 3},
        {'M', "Title", "Title", "Original legacy fixture", 4},
    };
    if (filtered) {
        for (unsigned i = 0; i < 500; ++i)
            rows.push_back({'X', std::to_string(1000+i), "", "Internal fixture", 4});
    }
    std::vector<unsigned char> bytes(80);
    auto put = [&](std::size_t pos, std::uint64_t value, unsigned width) {
        for (unsigned i = 0; i < width; ++i) bytes.at(pos + i) = (value >> (8*i)) & 255;
    };
    auto number = [&](std::uint64_t value, unsigned width) {
        auto pos = bytes.size(); bytes.resize(pos + width); put(pos, value, width);
    };
    auto str = [&](const std::string& value) {
        bytes.insert(bytes.end(), value.begin(), value.end()); bytes.push_back(0);
    };
    put(0, 0x044d495a, 4); put(4, 6, 2);
    for (unsigned i = 0; i < 16; ++i) bytes[8+i] = i + 1;
    put(24, rows.size(), 4); put(28, 1, 4); put(64, 1, 4); put(68, 0xffffffff, 4);
    put(56, bytes.size(), 8);
    for (const auto& mime : {"text/html", "text/css", "image/svg+xml", "text/javascript", "text/plain"}) str(mime);
    bytes.push_back(0);
    put(32, bytes.size(), 8);
    auto pointers = bytes.size(); bytes.resize(bytes.size() + rows.size()*8);
    put(40, bytes.size(), 8);
    for (unsigned i = 0; i < rows.size(); ++i) number(i, 4);
    put(48, bytes.size(), 8);
    auto clusterPointer = bytes.size(); number(0, 8);
    for (unsigned i = 0; i < rows.size(); ++i) {
        put(pointers + i*8, bytes.size(), 8);
        number(rows[i].mime, 2); bytes.push_back(0); bytes.push_back(rows[i].ns);
        number(0, 4); number(0, 4); number(i, 4);
        str(rows[i].path); str(rows[i].title);
    }
    put(clusterPointer, bytes.size(), 8); bytes.push_back(1);
    std::uint64_t offset = (rows.size()+1)*4;
    for (const auto& row : rows) { number(offset, 4); offset += row.data.size(); }
    number(offset, 4);
    for (const auto& row : rows) bytes.insert(bytes.end(), row.data.begin(), row.data.end());
    put(72, bytes.size(), 8); bytes.resize(bytes.size()+16);
    std::ofstream file(out, std::ios::binary);
    if (!file.write(reinterpret_cast<const char*>(bytes.data()), bytes.size())) throw std::runtime_error("legacy write failed");
}

void corruptMain(const fs::path& out) {
    zim::Archive a(out.string());
    const auto offset = a.getEntryByPath("Home").getItem().getDirectAccessInformation().offset;
    if (!offset) throw std::runtime_error("corrupt fixture needs uncompressed main data");
    std::fstream file(out, std::ios::in | std::ios::out | std::ios::binary);
    unsigned char pointers[8];
    file.seekg(48); file.read(reinterpret_cast<char*>(pointers), 8);
    std::uint64_t table = 0;
    for (unsigned i = 0; i < 8; ++i) table |= std::uint64_t(pointers[i]) << (8*i);
    unsigned char countBytes[4];
    file.seekg(28); file.read(reinterpret_cast<char*>(countBytes), 4);
    std::uint64_t count = 0;
    for (unsigned i = 0; i < 4; ++i) count |= std::uint64_t(countBytes[i]) << (8*i);
    std::uint64_t cluster = 0;
    for (std::uint64_t n = 0; n < count; ++n) {
        file.seekg(table + n*8); file.read(reinterpret_cast<char*>(pointers), 8);
        std::uint64_t candidate = 0;
        for (unsigned i = 0; i < 8; ++i) candidate |= std::uint64_t(pointers[i]) << (8*i);
        if (candidate <= offset && candidate > cluster) cluster = candidate;
    }
    if (!cluster) throw std::runtime_error("cannot locate main fixture cluster");
    file.seekp(cluster); file.put(static_cast<char>(0xff));
    if (!file) throw std::runtime_error("corrupt fixture mutation failed");
}

int main(int argc, char** argv) {
    try {
        if (argc != 3) throw std::runtime_error("usage: generate OUTPUT_DIR SOURCE_DIR");
        fs::create_directories(argv[1]);
        for (const auto& variant : {"fallback", "main", "non-html", "looping-main", "empty"}) {
            create(fs::path(argv[1]) / (std::string(variant) + ".zim"), argv[2], variant);
        }
        legacy(fs::path(argv[1]) / "legacy.zim");
        legacy(fs::path(argv[1]) / "legacy-filtered.zim", true);
        zim::Archive legacyArchive((fs::path(argv[1]) / "legacy.zim").string());
        if (legacyArchive.hasNewNamespaceScheme() || legacyArchive.getEntryByPath("A/page.html").getItem().getData().size() == 0)
            throw std::runtime_error("invalid legacy fixture");
        const auto corrupt = fs::path(argv[1]) / "unreadable-main.zim";
        create(corrupt, argv[2], "unreadable-main");
        corruptMain(corrupt);
        return 0;
    } catch (const std::exception& e) {
        std::cerr << "fixture generation failed: " << e.what() << '\n';
        return 1;
    }
}

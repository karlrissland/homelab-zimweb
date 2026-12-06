package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ArchivePath, Listen, ManagementListen, KiwixBinary, HelperBinary string
	Threads                                                          int
	ProbeInterval, ProbeTimeout                                      time.Duration
}

func Load(getenv func(string) string) (Config, error) {
	c := Config{
		ArchivePath: getenv("ZIMWEB_ARCHIVE_PATH"), Listen: ":8080",
		ManagementListen: "127.0.0.1:8081", KiwixBinary: "/usr/local/bin/kiwix-serve",
		HelperBinary: "/usr/local/bin/zimweb-archive", Threads: 4,
		ProbeInterval: 15 * time.Second, ProbeTimeout: 5 * time.Second,
	}
	for _, setting := range []struct {
		key string
		dst *string
	}{
		{"ZIMWEB_LISTEN", &c.Listen}, {"ZIMWEB_MANAGEMENT_LISTEN", &c.ManagementListen},
		{"ZIMWEB_KIWIX_BINARY", &c.KiwixBinary}, {"ZIMWEB_ARCHIVE_HELPER_BINARY", &c.HelperBinary},
	} {
		if value := getenv(setting.key); value != "" {
			*setting.dst = value
		}
	}
	for _, path := range []string{c.ArchivePath, c.KiwixBinary, c.HelperBinary} {
		if strings.TrimSpace(path) == "" || strings.Contains(path, "://") || strings.ContainsRune(path, 0) {
			return Config{}, fmt.Errorf("archive and binary paths must be nonempty filesystem paths")
		}
	}
	if c.ArchivePath == c.KiwixBinary || c.ArchivePath == c.HelperBinary {
		return Config{}, fmt.Errorf("archive path must not identify a configured executable")
	}
	if value := getenv("ZIMWEB_THREADS"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 256 {
			return Config{}, fmt.Errorf("ZIMWEB_THREADS must be between 1 and 256")
		}
		c.Threads = n
	}
	for _, setting := range []struct {
		key string
		dst *time.Duration
	}{{"ZIMWEB_PROBE_INTERVAL", &c.ProbeInterval}, {"ZIMWEB_PROBE_TIMEOUT", &c.ProbeTimeout}} {
		if value := getenv(setting.key); value != "" {
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return Config{}, fmt.Errorf("%s must be a positive duration", setting.key)
			}
			*setting.dst = d
		}
	}
	if c.ProbeInterval > time.Duration(1<<63-1)-c.ProbeTimeout {
		return Config{}, fmt.Errorf("probe freshness interval overflows")
	}
	ports := make([]int, 0, 2)
	for _, address := range []string{c.Listen, c.ManagementListen} {
		host, port, err := net.SplitHostPort(address)
		n, portErr := strconv.Atoi(port)
		if err != nil || portErr != nil || n < 1 || n > 65535 || (host != "" && host != "localhost" && net.ParseIP(host) == nil) {
			return Config{}, fmt.Errorf("listen address must use an IP or localhost and a valid port")
		}
		ports = append(ports, n)
	}
	if ports[0] == ports[1] {
		return Config{}, fmt.Errorf("reader and management ports must not collide")
	}
	return c, nil
}

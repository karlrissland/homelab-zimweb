package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	env := map[string]string{"ZIMWEB_ARCHIVE_PATH": "/archives/books with spaces.zim"}
	c, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if c.Threads != 4 || c.ProbeTimeout != 5*time.Second || c.ProbeInterval != 15*time.Second || c.ArchivePath != env["ZIMWEB_ARCHIVE_PATH"] {
		t.Fatalf("incorrect defaults: %+v", c)
	}
	for _, tc := range []struct{ key, value string }{
		{"ZIMWEB_ARCHIVE_PATH", ""},
		{"ZIMWEB_ARCHIVE_PATH", "https://example.invalid/a.zim"},
		{"ZIMWEB_THREADS", "0"},
		{"ZIMWEB_THREADS", "257"},
		{"ZIMWEB_PROBE_TIMEOUT", "-1s"},
		{"ZIMWEB_PROBE_INTERVAL", "nonsense"},
		{"ZIMWEB_MANAGEMENT_LISTEN", ":8080"},
		{"ZIMWEB_LISTEN", "invalid"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			values := map[string]string{"ZIMWEB_ARCHIVE_PATH": "/data/archive.zim", tc.key: tc.value}
			if _, err := Load(func(k string) string { return values[k] }); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
}

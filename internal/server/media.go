package server

import (
	"mime"
	"path"
	"strings"
	"unicode"
)

func Download(contentType string) (bool, error) {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false, err
	}
	media = strings.ToLower(media)
	if strings.HasPrefix(media, "image/") || strings.HasPrefix(media, "audio/") ||
		strings.HasPrefix(media, "video/") || strings.HasPrefix(media, "font/") {
		return false, nil
	}
	switch media {
	case "text/html", "application/xhtml+xml", "text/plain", "application/pdf",
		"application/json", "application/xml", "text/xml", "text/css", "text/javascript",
		"application/javascript", "application/x-javascript", "application/wasm",
		"application/font-woff", "application/vnd.ms-fontobject", "application/x-font-ttf",
		"application/x-font-opentype", "application/x-font-woff":
		return false, nil
	default:
		return true, nil
	}
}

func disposition(entryPath string) string {
	name := path.Base(entryPath)
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\\' {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == "/" {
		name = "download"
	}
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

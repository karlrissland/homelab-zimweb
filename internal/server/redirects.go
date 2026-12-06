package server

import (
	"fmt"
	"net/url"
	"strings"

	"homelab-zimweb/internal/archive"
)

func redirect(origin, prefix, location string) (string, error) {
	u, err := url.Parse(location)
	if err != nil || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("invalid upstream redirect")
	}
	base, err := url.Parse(origin)
	if err != nil {
		return "", err
	}
	if u.Host != "" && u.Host != base.Host {
		if u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https" {
			return "", fmt.Errorf("unsupported external redirect scheme")
		}
		host := u.Hostname()
		if host == "localhost" || host == "127.0.0.1" || host == "::1" {
			return "", fmt.Errorf("unrelated loopback redirect")
		}
		return location, nil
	}
	if strings.HasPrefix(u.EscapedPath(), prefix+"/") {
		return archive.PublicURL(origin, prefix, location)
	}
	return "", fmt.Errorf("redirect targets a private reader endpoint")
}

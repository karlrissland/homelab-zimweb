package archive

import (
	"fmt"
	"net/url"
	"strings"
)

func PublicURL(origin, prefix, href string) (string, error) {
	u, err := url.Parse(href)
	if err != nil || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("invalid private content URL")
	}
	base, err := url.Parse(origin)
	if err != nil {
		return "", err
	}
	if (u.Scheme != "" && (u.Host == "" || u.Scheme != base.Scheme)) ||
		(u.Host != "" && u.Host != base.Host) {
		return "", fmt.Errorf("result URL has a foreign origin")
	}
	path := u.EscapedPath()
	if !strings.HasPrefix(path, prefix+"/") {
		return "", fmt.Errorf("URL is outside the selected archive")
	}
	path = strings.TrimPrefix(path, prefix)
	if strings.HasPrefix(path, "//") {
		path = "/%2F" + path[2:]
	}
	decoded, err := url.PathUnescape(path)
	if err != nil {
		return "", err
	}
	return (&url.URL{Path: decoded, RawPath: path, RawQuery: u.RawQuery, Fragment: u.Fragment, RawFragment: u.RawFragment}).String(), nil
}

func EntryURL(path string) string {
	u := &url.URL{Path: "/" + path}
	if strings.HasPrefix(path, "/") {
		u.RawPath = "/%2F" + (&url.URL{Path: path[1:]}).EscapedPath()
	}
	return u.String()
}

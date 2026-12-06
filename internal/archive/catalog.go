package archive

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func Discover(ctx context.Context, origin string, fingerprint Fingerprint, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, "GET", origin+"/catalog/v2/entries", nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("reader catalog request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return "", fmt.Errorf("reader catalog returned %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1024*1024+1))
	if err != nil || len(body) > 1024*1024 {
		return "", fmt.Errorf("reader catalog is unreadable or oversized")
	}
	var feed struct {
		XMLName xml.Name `xml:"feed"`
		Entries []struct {
			ID    string `xml:"id"`
			Links []struct {
				Type string `xml:"type,attr"`
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(body, &feed); err != nil {
		return "", fmt.Errorf("invalid reader catalog: %w", err)
	}
	if len(feed.Entries) != 1 || strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(feed.Entries[0].ID, "urn:uuid:"), "-", "")) != fingerprint.UUID {
		return "", fmt.Errorf("catalog does not identify the selected archive")
	}
	prefix := ""
	for _, link := range feed.Entries[0].Links {
		if link.Type != "text/html" {
			continue
		}
		u, err := url.Parse(link.Href)
		if err != nil || u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" ||
			!strings.HasPrefix(u.EscapedPath(), "/content/") || strings.TrimPrefix(u.EscapedPath(), "/content/") == "" ||
			strings.Contains(strings.TrimPrefix(u.EscapedPath(), "/content/"), "/") || prefix != "" {
			return "", fmt.Errorf("invalid archive content prefix")
		}
		prefix = u.EscapedPath()
	}
	if prefix == "" {
		return "", fmt.Errorf("catalog has no archive content prefix")
	}
	return prefix, nil
}

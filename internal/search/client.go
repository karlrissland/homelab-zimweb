package search

import (
	"context"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Client struct {
	http  *http.Client
	slots chan struct{}
}

func NewClient() *Client {
	return &Client{
		http: &http.Client{Transport: &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 4},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		slots: make(chan struct{}, 4),
	}
}

func (c *Client) Search(ctx context.Context, r Request) (Result, error) {
	result := Result{Generation: r.Generation, ReaderGeneration: r.ReaderGeneration}
	if !utf8.ValidString(r.Query) {
		return result, &Error{Code: "invalid-query"}
	}
	query := strings.TrimSpace(r.Query)
	if len(query) > 512 {
		return result, &Error{Code: "invalid-query"}
	}
	if r.Offset > math.MaxUint32-20 {
		return result, &Error{Code: "invalid-offset"}
	}
	if query == "" {
		result.State = "blank-query"
		return result, nil
	}
	origin, err := url.Parse(r.Origin)
	if err != nil || origin.Scheme != "http" || origin.User != nil || origin.Path != "" ||
		origin.RawQuery != "" || origin.Fragment != "" || !net.ParseIP(origin.Hostname()).IsLoopback() {
		return result, &Error{Code: "invalid-origin", Cause: err}
	}
	if !strings.HasPrefix(r.Prefix, "/content/") || strings.Contains(strings.TrimPrefix(r.Prefix, "/content/"), "/") {
		return result, &Error{Code: "invalid-archive"}
	}
	content, err := url.PathUnescape(strings.TrimPrefix(r.Prefix, "/content/"))
	if err != nil || content == "" {
		return result, &Error{Code: "invalid-archive", Cause: err}
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return result, &Error{Code: "canceled", Cause: ctx.Err()}
	default:
		return result, &Error{Code: "busy"}
	}
	origin.Path = "/search"
	origin.RawQuery = url.Values{
		"content": {content}, "pattern": {query}, "format": {"xml"},
		"start": {strconv.FormatUint(r.Offset, 10)}, "pageLength": {"20"},
	}.Encode()
	request, err := http.NewRequestWithContext(ctx, "GET", origin.String(), nil)
	if err != nil {
		return result, &Error{Code: "invalid-request", Cause: err}
	}
	response, err := c.http.Do(request)
	if err != nil {
		return result, &Error{Code: "execution", Cause: err}
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if err != nil {
		return result, &Error{Code: "execution", Cause: err}
	}
	if len(body) > 1<<20 {
		return result, &Error{Code: "response-limit"}
	}
	media, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || (media != "application/xml" && media != "text/xml" && media != "application/rss+xml") {
		return result, &Error{Code: "protocol", Cause: err}
	}
	if response.StatusCode == 404 && unavailable(body) {
		result.State = "unavailable"
		return result, nil
	}
	if response.StatusCode != 200 {
		return result, &Error{Code: "upstream"}
	}
	rows, total, err := decodeResults(body, r.Origin, r.Prefix)
	if err != nil {
		return result, &Error{Code: "protocol", Cause: err}
	}
	result.Rows, result.EstimatedTotal, result.State = rows, total, "matches"
	if len(rows) == 0 {
		result.State = "zero-matches"
	}
	return result, nil
}

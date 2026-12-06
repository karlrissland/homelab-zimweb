package server

import (
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"homelab-zimweb/internal/supervisor"
)

type Reader struct {
	session   *supervisor.Session
	helper    listingHelper
	transport *http.Transport
}

func NewReader(session *supervisor.Session, helper listingHelper) *Reader {
	return &Reader{session: session, helper: helper, transport: &http.Transport{
		Proxy: nil, DisableCompression: true,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		ResponseHeaderTimeout: 30 * time.Second, IdleConnTimeout: time.Minute,
	}}
}

func (s *Reader) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		w.Header().Set("Allow", "GET, HEAD")
		failure(w, 405)
		return
	}
	snapshot := s.session.Snapshot()
	if snapshot.State != "ready" {
		failure(w, 503)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/") || strings.ContainsRune(r.URL.Path, 0) {
		failure(w, 400)
		return
	}
	if r.URL.Path == "/" {
		s.index(w, r, snapshot)
		return
	}
	base, err := url.Parse(snapshot.ReaderOrigin)
	if err != nil {
		log.Printf("reader origin invalid: %v", err)
		failure(w, 502)
		return
	}
	prefix, err := url.PathUnescape(snapshot.PrivatePrefix)
	if err != nil {
		failure(w, 502)
		return
	}
	proxy := &httputil.ReverseProxy{
		Transport: s.transport,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.Out.URL.Scheme, p.Out.URL.Host = base.Scheme, base.Host
			p.Out.URL.Path = prefix + p.In.URL.Path
			p.Out.URL.RawPath = snapshot.PrivatePrefix + p.In.URL.EscapedPath()
			p.Out.URL.RawQuery = p.In.URL.RawQuery
			p.Out.Host = base.Host
		},
		ModifyResponse: func(response *http.Response) error {
			if response.StatusCode >= 300 && response.StatusCode < 400 && response.Header.Get("Location") != "" {
				location, err := redirect(snapshot.ReaderOrigin, snapshot.PrivatePrefix, response.Header.Get("Location"))
				if err != nil {
					return &protocolError{err.Error()}
				}
				response.Header.Set("Location", location)
			}
			if response.StatusCode == 200 || response.StatusCode == 206 {
				download, err := Download(response.Header.Get("Content-Type"))
				if err != nil {
					return &protocolError{"missing or invalid content type"}
				}
				if download {
					response.Header.Set("Content-Disposition", disposition(r.URL.Path))
					response.Header.Set("X-Content-Type-Options", "nosniff")
				}
			}
			if response.StatusCode >= 400 {
				if snapshot.Main.Status == "usable" && r.URL.Path == "/"+snapshot.Main.Path {
					s.session.MainFailed()
				}
				if response.StatusCode >= 500 {
					log.Printf("archive entry retrieval failed: status=%d", response.StatusCode)
				}
				response.Body.Close()
				message := http.StatusText(response.StatusCode) + "\n"
				response.Body = http.NoBody
				if r.Method != "HEAD" {
					response.Body = io.NopCloser(strings.NewReader(message))
				}
				response.ContentLength = int64(len(message))
				contentRange := response.Header.Get("Content-Range")
				response.Header = http.Header{"Content-Type": {"text/plain; charset=utf-8"}}
				if contentRange != "" {
					response.Header.Set("Content-Range", contentRange)
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, request *http.Request, err error) {
			log.Printf("reader request failure: %v", err)
			var protocol *protocolError
			if request.Context().Err() == nil && !errors.As(err, &protocol) {
				s.session.Failure("reader-transport")
			}
			failure(w, 502)
		},
	}
	proxy.ServeHTTP(w, r)
}

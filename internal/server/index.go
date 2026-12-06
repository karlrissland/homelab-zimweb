package server

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/supervisor"
)

//go:embed templates/index.html
var indexHTML string

var indexTemplate = template.Must(template.New("index").Parse(indexHTML))

type listingHelper interface {
	Do(context.Context, archive.Request) (archive.Response, error)
}

func (s *Reader) index(w http.ResponseWriter, r *http.Request, snapshot supervisor.Snapshot) {
	if snapshot.Main.Status == "usable" {
		target, err := url.Parse(archive.EntryURL(snapshot.Main.Path))
		if err != nil {
			failure(w, 502)
			return
		}
		target.RawQuery = r.URL.RawQuery
		http.Redirect(w, r, target.String(), http.StatusFound)
		return
	}
	if s.helper == nil || snapshot.Fingerprint == nil {
		failure(w, 503)
		return
	}
	start := snapshot.Begin
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		failure(w, 400)
		return
	}
	if values, ok := query["cursor"]; ok {
		if len(values) != 1 {
			failure(w, 400)
			return
		}
		start, err = decodeCursor(values[0], snapshot.Generation, snapshot.Begin, snapshot.End)
		if err != nil {
			status := err.(*cursorError).Status
			if status == 409 {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(409)
				if r.Method != "HEAD" {
					w.Write([]byte(`<p>Browsing session expired. <a href="/">Start again</a>.</p>`))
				}
			} else {
				failure(w, status)
			}
			return
		}
	}
	result, err := s.helper.Do(r.Context(), archive.Request{Operation: "list", Expected: snapshot.Fingerprint, Start: &start})
	if err != nil {
		log.Printf("fallback listing failed: %v", err)
		var operation *archive.OperationError
		if errors.As(err, &operation) {
			switch operation.Code {
			case "missing-archive", "unreadable-archive", "source-unavailable", "source-changed",
				"replacement-required", "invalid-archive", "unsupported-input":
				s.session.Failure(operation.Code)
				failure(w, 503)
			default:
				failure(w, 502)
			}
		} else if errors.Is(err, archive.ErrBusy) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			failure(w, 503)
		} else {
			failure(w, 502)
		}
		return
	}
	if err := archive.ValidateList(result, *snapshot.Fingerprint, start, snapshot.Begin, snapshot.End); err != nil {
		log.Printf("fallback protocol failure: %v", err)
		var operation *archive.OperationError
		if errors.As(err, &operation) {
			s.session.Failure(operation.Code)
		}
		failure(w, 502)
		return
	}
	current := s.session.Snapshot()
	if current.State != "ready" || current.Generation != snapshot.Generation || current.ReaderGeneration != snapshot.ReaderGeneration {
		failure(w, 503)
		return
	}
	type displayRow struct{ URL, Title, Action, Error string }
	page := struct {
		Rows            []displayRow
		Next            string
		Empty, Filtered bool
	}{Empty: result.Begin == result.End, Filtered: len(result.Rows) == 0 && result.Begin != result.End}
	for _, row := range result.Rows {
		title := row.Title
		if title == "" {
			title = row.Path
		}
		action, rowError := "View", row.Error
		if rowError == "" {
			download, err := Download(row.MIME)
			if err != nil {
				log.Printf("fallback row MIME invalid: %v", err)
				rowError = "Invalid content type"
			} else if download {
				action = "Download"
			}
		}
		page.Rows = append(page.Rows, displayRow{archive.EntryURL(row.Path), title, action, rowError})
	}
	if result.HasMore {
		page.Next = "?cursor=" + encodeCursor(snapshot.Generation, result.Next)
	}
	var body bytes.Buffer
	if err := indexTemplate.Execute(&body, page); err != nil {
		log.Printf("fallback rendering failed: %v", err)
		failure(w, 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.Itoa(body.Len()))
	if r.Method != "HEAD" {
		w.Write(body.Bytes())
	}
}

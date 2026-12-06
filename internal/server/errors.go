package server

import (
	"fmt"
	"net/http"
)

type protocolError struct{ detail string }

func (e *protocolError) Error() string { return "upstream protocol: " + e.detail }

func failure(w http.ResponseWriter, status int) {
	w.Header().Del("Content-Disposition")
	w.Header().Del("Location")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if status == 503 {
		w.Header().Set("Retry-After", "1")
	}
	http.Error(w, fmt.Sprintf("%d %s", status, http.StatusText(status)), status)
}

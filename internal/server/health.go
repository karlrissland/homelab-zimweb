package server

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"homelab-zimweb/internal/supervisor"
)

func NewManagement(session *supervisor.Session) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			failure(w, http.StatusMethodNotAllowed)
			return
		}
		snapshot := session.Snapshot()
		switch r.URL.Path {
		case "/healthz":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Write([]byte("ok\n"))
		case "/readyz":
			if snapshot.State != "ready" {
				failure(w, 503)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Write([]byte("ready\n"))
		case "/status":
			status := struct {
				State         string     `json:"state"`
				FailureCode   string     `json:"failureCode,omitempty"`
				LastProbeTime *time.Time `json:"lastProbeTime,omitempty"`
			}{State: snapshot.State, FailureCode: snapshot.FailureCode}
			if !snapshot.LastProbeTime.IsZero() {
				status.LastProbeTime = &snapshot.LastProbeTime
			}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(status); err != nil {
				log.Printf("management response failed: %v", err)
			}
		default:
			failure(w, http.StatusNotFound)
		}
	})
}

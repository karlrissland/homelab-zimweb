package supervisor

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"sync"
	"time"

	"homelab-zimweb/internal/archive"
)

type Snapshot struct {
	State, FailureCode, Generation, PrivatePrefix, ReaderOrigin string
	ReaderGeneration                                            uint64
	LastProbeTime                                               time.Time
	Fingerprint                                                 *archive.Fingerprint
	Main                                                        archive.Main
	Begin, End                                                  uint64
	SearchCapability                                            string
	HelperStatus, ReaderStatus                                  string
}

type Session struct {
	mu         sync.RWMutex
	data       Snapshot
	freshness  time.Duration
	mainFailed bool
}

func NewSession(freshness time.Duration) (*Session, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return nil, fmt.Errorf("create instance generation: %w", err)
	}
	return &Session{freshness: freshness, data: Snapshot{
		State: "preparing", Generation: hex.EncodeToString(token[:]), SearchCapability: "unknown",
		HelperStatus: "pending", ReaderStatus: "stopped",
	}}, nil
}

func (s *Session) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d := s.data
	if d.Fingerprint != nil {
		fp := *d.Fingerprint
		d.Fingerprint = &fp
	}
	if d.State == "ready" && time.Since(d.LastProbeTime) > s.freshness {
		d.State, d.FailureCode = "recovering", "source-stale"
		d.HelperStatus = "stale"
	}
	return d
}

func (s *Session) Observe(r archive.Response) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.State == "replacement-required" {
		return &archive.OperationError{Code: "replacement-required"}
	}
	if s.data.Fingerprint != nil && !s.data.Fingerprint.Same(r.Fingerprint) {
		s.transition("replacement-required", "replacement-required")
		return &archive.OperationError{Code: "replacement-required"}
	}
	fp := r.Fingerprint
	s.data.Fingerprint, s.data.Main = &fp, r.Main
	if s.mainFailed && s.data.Main.Status == "usable" {
		s.data.Main = archive.Main{Status: "unreadable"}
	}
	s.data.Begin, s.data.End, s.data.LastProbeTime = r.Begin, r.End, time.Now()
	s.data.HelperStatus = "responsive"
	return nil
}

func (s *Session) ReaderStarted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.ReaderGeneration++
	s.mainFailed = false
	s.data.SearchCapability = "unknown"
	s.data.ReaderStatus = "starting"
	s.data.PrivatePrefix, s.data.ReaderOrigin = "", ""
	if s.data.State != "replacement-required" {
		s.transition("preparing", "")
	}
}

func (s *Session) Ready(prefix, origin string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.State == "replacement-required" || s.data.State == "stopping" || s.data.Fingerprint == nil {
		return
	}
	s.data.PrivatePrefix, s.data.ReaderOrigin = prefix, origin
	s.data.ReaderStatus = "ready"
	s.transition("ready", "")
}

func (s *Session) Failure(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.State == "replacement-required" || s.data.State == "stopping" {
		return
	}
	state := "recovering"
	if code == "reader-exited" {
		s.data.ReaderStatus = "exited"
	}
	if code == "replacement-required" {
		state = "replacement-required"
	} else if (code == "invalid-archive" || code == "unsupported-input") && s.data.Fingerprint == nil {
		state = "failed"
	}
	s.transition(state, code)
}

func (s *Session) MainFailed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Main = archive.Main{Status: "unreadable"}
	s.mainFailed = true
}

func (s *Session) Stopping() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transition("stopping", "")
}

func (s *Session) transition(state, code string) {
	if s.data.State != state || s.data.FailureCode != code {
		log.Printf("archive state=%s failure=%s", state, code)
	}
	s.data.State, s.data.FailureCode = state, code
}

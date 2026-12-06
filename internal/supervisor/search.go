package supervisor

import (
	"context"
	"time"

	"homelab-zimweb/internal/search"
)

func (p *Process) Search(ctx context.Context, query string, offset uint64) (search.Result, error) {
	snapshot := p.session.Snapshot()
	if snapshot.State != "ready" {
		return search.Result{}, &search.Error{Code: "unready"}
	}
	result, err := p.searchClient.Search(ctx, search.Request{
		Origin: snapshot.ReaderOrigin, Prefix: snapshot.PrivatePrefix, Query: query, Offset: offset,
		Generation: snapshot.Generation, ReaderGeneration: snapshot.ReaderGeneration,
	})
	if err != nil {
		return result, err
	}
	capability := ""
	switch result.State {
	case "matches", "zero-matches":
		capability = "available"
	case "unavailable":
		capability = "unavailable"
	}
	if !p.session.acceptSearch(snapshot.Generation, snapshot.ReaderGeneration, capability) {
		return search.Result{}, &search.Error{Code: "stale"}
	}
	return result, nil
}

func (s *Session) acceptSearch(generation string, readerGeneration uint64, capability string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.State != "ready" || time.Since(s.data.LastProbeTime) > s.freshness ||
		s.data.Generation != generation || s.data.ReaderGeneration != readerGeneration {
		return false
	}
	if capability != "" {
		s.data.SearchCapability = capability
	}
	return true
}

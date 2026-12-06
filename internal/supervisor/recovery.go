package supervisor

import (
	"context"
	"errors"
	"log"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
)

type recoveryProcess interface {
	Alive() bool
	Origin() string
	Start(context.Context) error
	Verify(context.Context) error
	Stop(context.Context) error
}

type Recovery struct {
	config  config.Config
	reader  recoveryProcess
	session *Session
}

func NewRecovery(c config.Config, reader recoveryProcess, session *Session) *Recovery {
	return &Recovery{config: c, reader: reader, session: session}
}

func (r *Recovery) Attempt(parent context.Context) (err error) {
	snapshot := r.session.Snapshot()
	if snapshot.State == "replacement-required" || snapshot.State == "failed" {
		if r.reader.Alive() {
			ctx, cancel := context.WithTimeout(parent, r.config.ProbeTimeout)
			defer cancel()
			if err := r.reader.Stop(ctx); err != nil {
				return err
			}
		}
		return &archive.OperationError{Code: snapshot.FailureCode}
	}
	ctx, cancel := context.WithTimeout(parent, r.config.ProbeTimeout)
	defer cancel()
	stopAttempted := false
	defer func() {
		if err == nil {
			return
		}
		code := "reader-verification"
		var operation *archive.OperationError
		if errors.As(err, &operation) {
			code = operation.Code
		}
		r.session.Failure(code)
		if r.reader.Alive() && !stopAttempted {
			stop, cancel := context.WithTimeout(context.Background(), r.config.ProbeTimeout)
			defer cancel()
			err = errors.Join(err, r.reader.Stop(stop))
		}
	}()
	if r.reader.Alive() && snapshot.State == "ready" {
		return r.reader.Verify(ctx)
	}
	if r.reader.Alive() {
		stopAttempted = true
		if err := r.reader.Stop(ctx); err != nil {
			return err
		}
		stopAttempted = false
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.reader.Start(ctx); err != nil {
		return err
	}
	for {
		snapshot := r.session.Snapshot()
		prefix, err := archive.Discover(ctx, r.reader.Origin(), *snapshot.Fingerprint, r.config.ProbeTimeout)
		if err == nil {
			if !r.reader.Alive() {
				return errors.New("reader exited during startup")
			}
			r.session.Ready(prefix, r.reader.Origin())
			return nil
		}
		timer := time.NewTimer(50 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return errors.Join(err, ctx.Err())
		case <-timer.C:
		}
	}
}

func (r *Recovery) Run(ctx context.Context) {
	delay, backoff := time.Duration(0), time.Second
	for {
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		err := r.Attempt(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("archive recovery attempt failed: %v", err)
			delay, backoff = backoff, min(2*backoff, 30*time.Second)
		} else {
			delay, backoff = r.config.ProbeInterval, time.Second
		}
	}
}

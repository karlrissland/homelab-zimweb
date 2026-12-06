package archive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"sync"
	"time"
)

var ErrBusy = errors.New("archive helper is busy or stalled")

type work struct {
	request  Request
	callers  []context.Context
	done     chan struct{}
	response Response
	err      error
	cancel   context.CancelFunc
}

func (w *work) live() bool {
	for _, ctx := range w.callers {
		if ctx.Err() == nil {
			return true
		}
	}
	return false
}

type Helper struct {
	mu      sync.Mutex
	queue   []*work
	probe   *work
	active  *work
	blocked bool
	wake    chan struct{}
	ctx     context.Context
	cancel  context.CancelFunc
	binary  string
	path    string
	timeout time.Duration
	execute func(context.Context, Request) (Response, error)
}

func NewHelper(binary, path string, timeout time.Duration) *Helper {
	ctx, cancel := context.WithCancel(context.Background())
	h := &Helper{binary: binary, path: path, timeout: timeout, wake: make(chan struct{}, 1), ctx: ctx, cancel: cancel}
	h.execute = h.command
	go h.loop()
	return h
}

func (h *Helper) Close() { h.cancel() }

func (h *Helper) Do(ctx context.Context, request Request) (Response, error) {
	timeout := h.timeout
	if request.Operation == "list" {
		timeout = 30 * time.Second
	} else if request.Operation != "probe" {
		return Response{}, fmt.Errorf("unsupported helper operation")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request.Version, request.Path = 1, h.path
	h.mu.Lock()
	if h.ctx.Err() != nil || h.blocked {
		h.mu.Unlock()
		return Response{}, ErrBusy
	}
	w := &work{request: request, callers: []context.Context{ctx}, done: make(chan struct{})}
	if request.Operation == "probe" {
		if h.probe != nil {
			w = h.probe
			w.callers = append(w.callers, ctx)
		} else {
			h.probe = w
		}
	} else {
		h.prune()
		if len(h.queue) >= 4 {
			h.mu.Unlock()
			return Response{}, ErrBusy
		}
		h.queue = append(h.queue, w)
	}
	h.mu.Unlock()
	select {
	case h.wake <- struct{}{}:
	default:
	}
	select {
	case <-w.done:
		return w.response, w.err
	case <-ctx.Done():
		h.mu.Lock()
		if h.active == w && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			h.blocked = true
		}
		if h.active == w && !w.live() && w.cancel != nil {
			w.cancel()
		}
		h.prune()
		h.mu.Unlock()
		return Response{}, ctx.Err()
	case <-h.ctx.Done():
		return Response{}, h.ctx.Err()
	}
}

func (h *Helper) prune() {
	kept := h.queue[:0]
	for _, w := range h.queue {
		if w.live() {
			kept = append(kept, w)
		}
	}
	h.queue = kept
	if h.probe != nil && !h.probe.live() {
		h.probe = nil
	}
}

func (h *Helper) loop() {
	for {
		h.mu.Lock()
		h.prune()
		w := h.probe
		if w != nil {
			h.probe = nil
		} else if len(h.queue) != 0 {
			w, h.queue = h.queue[0], h.queue[1:]
		}
		if w == nil {
			h.mu.Unlock()
			select {
			case <-h.ctx.Done():
				return
			case <-h.wake:
				continue
			}
		}
		ctx, cancel := context.WithTimeout(h.ctx, h.timeout)
		w.cancel, h.active = cancel, w
		fn := h.execute
		h.mu.Unlock()
		stop := context.AfterFunc(ctx, func() {
			h.mu.Lock()
			if h.active == w {
				h.blocked = true
			}
			h.mu.Unlock()
		})
		response, err := fn(ctx, w.request)
		stop()
		cancel()
		h.mu.Lock()
		w.response, w.err = response, err
		h.active, h.blocked = nil, false
		close(w.done)
		h.mu.Unlock()
	}
}

type cappedBuffer struct{ bytes.Buffer }

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if len(p) > 1024*1024-b.Len() {
		return 0, fmt.Errorf("helper output exceeds 1 MiB")
	}
	return b.Buffer.Write(p)
}

func (h *Helper) command(ctx context.Context, request Request) (Response, error) {
	input, err := json.Marshal(request)
	if err != nil {
		return Response{}, err
	}
	cmd := exec.CommandContext(ctx, h.binary)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr cappedBuffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if stderr.Len() != 0 {
		log.Printf("archive helper diagnostic: %s", stderr.String())
	}
	if ctx.Err() != nil {
		return Response{}, ctx.Err()
	}
	var result Response
	decoder := json.NewDecoder(&stdout)
	decoder.DisallowUnknownFields()
	if parseErr := decoder.Decode(&result); parseErr != nil {
		return Response{}, fmt.Errorf("invalid helper response: %w", parseErr)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return Response{}, fmt.Errorf("trailing helper response data")
	}
	if validateErr := result.Validate(); validateErr != nil {
		return Response{}, validateErr
	}
	if request.Operation == "probe" && result.Main.Status == "" {
		return Response{}, fmt.Errorf("probe response has no main-entry state")
	}
	if err != nil {
		return Response{}, fmt.Errorf("helper exited without a categorized failure: %w", err)
	}
	if request.Expected != nil && !request.Expected.Same(result.Fingerprint) {
		return Response{}, &OperationError{Code: "replacement-required"}
	}
	return result, nil
}

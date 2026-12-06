package supervisor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"
	"sync"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
	"homelab-zimweb/internal/search"
)

type Process struct {
	mu           sync.Mutex
	cmd          *exec.Cmd
	done         chan struct{}
	stopping     bool
	origin       string
	session      *Session
	helper       *archive.Helper
	config       config.Config
	searchClient *search.Client
}

func NewProcess(c config.Config, helper *archive.Helper, session *Session) *Process {
	return &Process{config: c, helper: helper, session: session, searchClient: search.NewClient()}
}

func (p *Process) Alive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.alive()
}

func (p *Process) alive() bool {
	if p.cmd == nil {
		return false
	}
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

func (p *Process) Origin() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.origin
}

func (p *Process) startCommand(binary string, args ...string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.alive() {
		return fmt.Errorf("reader process is still alive")
	}
	cmd := exec.Command(binary, args...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start reader: %w", err)
	}
	done := make(chan struct{})
	p.cmd, p.done, p.stopping = cmd, done, false
	go func() {
		err := cmd.Wait()
		p.mu.Lock()
		if p.session != nil && !p.stopping {
			log.Printf("reader exited: %v", err)
			p.session.Failure("reader-exited")
		}
		close(done)
		p.mu.Unlock()
	}()
	return nil
}

func (p *Process) Start(ctx context.Context) error {
	if p.Alive() {
		return fmt.Errorf("reader process is still alive")
	}
	expected := p.session.Snapshot().Fingerprint
	before, err := p.helper.Do(ctx, archive.Request{Operation: "probe", Expected: expected})
	if err != nil {
		return err
	}
	if err := p.session.Observe(before); err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("allocate private reader port: %w", err)
	}
	address := listener.Addr().(*net.TCPAddr)
	port := address.Port
	if err := listener.Close(); err != nil {
		return err
	}
	p.mu.Lock()
	p.origin = "http://127.0.0.1:" + strconv.Itoa(port)
	p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := p.startCommand(p.config.KiwixBinary, "-i", "127.0.0.1", "-p", strconv.Itoa(port),
		"-n", "-t", strconv.Itoa(p.config.Threads), "-a", strconv.Itoa(os.Getpid()), p.config.ArchivePath); err != nil {
		return err
	}
	p.session.ReaderStarted()
	after, err := p.helper.Do(ctx, archive.Request{Operation: "probe", Expected: &before.Fingerprint})
	if err != nil {
		p.session.Failure("reader-source-check")
		return err
	}
	return p.session.Observe(after)
}

func (p *Process) Verify(ctx context.Context) error {
	if !p.Alive() {
		return fmt.Errorf("reader process is not alive")
	}
	expected := p.session.Snapshot().Fingerprint
	probe, err := p.helper.Do(ctx, archive.Request{Operation: "probe", Expected: expected})
	if err != nil {
		return err
	}
	if err := p.session.Observe(probe); err != nil {
		return err
	}
	prefix, err := archive.Discover(ctx, p.Origin(), probe.Fingerprint, p.config.ProbeTimeout)
	if err != nil {
		return err
	}
	if !p.Alive() {
		return fmt.Errorf("reader exited during verification")
	}
	p.session.Ready(prefix, p.Origin())
	return nil
}
func (p *Process) Stop(ctx context.Context) error {
	p.mu.Lock()
	if !p.alive() {
		p.mu.Unlock()
		return nil
	}
	p.stopping = true
	cmd, done := p.cmd, p.done
	p.mu.Unlock()
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop reader: %w", err)
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("reader has not exited: %w", ctx.Err())
	}
}

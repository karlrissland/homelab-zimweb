package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
	"homelab-zimweb/internal/server"
	"homelab-zimweb/internal/supervisor"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx); err != nil {
		log.Printf("zimweb stopped: %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	helper := archive.NewHelper(c.HelperBinary, c.ArchivePath, c.ProbeTimeout)
	defer helper.Close()
	session, err := supervisor.NewSession(c.ProbeInterval + c.ProbeTimeout)
	if err != nil {
		return err
	}
	reader := supervisor.NewProcess(c, helper, session)
	defer func() {
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := reader.Stop(stop); err != nil {
			log.Printf("reader shutdown incomplete: %v", err)
		}
	}()
	readerListener, err := net.Listen("tcp", c.Listen)
	if err != nil {
		return fmt.Errorf("reader listener: %w", err)
	}
	managementListener, err := net.Listen("tcp", c.ManagementListen)
	if err != nil {
		if closeErr := readerListener.Close(); closeErr != nil {
			log.Printf("reader listener cleanup failed: %v", closeErr)
		}
		return fmt.Errorf("management listener: %w", err)
	}
	readerHTTP := &http.Server{Handler: server.NewReader(session, helper),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 32768}
	managementHTTP := &http.Server{Handler: server.NewManagement(session),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 32768}
	defer func() {
		if err := readerHTTP.Close(); err != nil {
			log.Printf("reader HTTP cleanup failed: %v", err)
		}
		if err := managementHTTP.Close(); err != nil {
			log.Printf("management HTTP cleanup failed: %v", err)
		}
	}()
	serveErr := make(chan error, 2)
	controllerDone := make(chan struct{})
	go func() { serveErr <- readerHTTP.Serve(readerListener) }()
	go func() { serveErr <- managementHTTP.Serve(managementListener) }()
	go func() {
		defer close(controllerDone)
		supervisor.NewRecovery(c, reader, session).Run(ctx)
	}()
	select {
	case err := <-serveErr:
		cancelRun()
		<-controllerDone
		return fmt.Errorf("HTTP serving failed: %w", err)
	case <-ctx.Done():
		session.Stopping()
		<-controllerDone
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return errors.Join(readerHTTP.Shutdown(shutdown), managementHTTP.Shutdown(shutdown))
	}
}

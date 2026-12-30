package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

const (
	patience = 5 * time.Second
	slowBody = "finished"
)

// runningServer atiende una sola petición lenta, que termina cuando se cierra release.
type runningServer struct {
	stop     context.CancelFunc
	release  chan struct{}
	stopped  chan error
	response chan string
}

func startWithSlowRequest(t *testing.T, drainTimeout time.Duration) runningServer {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening: %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	running := runningServer{
		stop:     stop,
		release:  make(chan struct{}),
		stopped:  make(chan error, 1),
		response: make(chan string, 1),
	}

	arrived := make(chan struct{})
	server := &http.Server{
		ReadHeaderTimeout: patience,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(arrived)
			<-running.release
			_, _ = io.WriteString(w, slowBody)
		}),
	}
	go func() { running.stopped <- serve(ctx, slog.New(slog.DiscardHandler), server, listener, drainTimeout) }()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String(), nil)
	if err != nil {
		t.Fatalf("creating request: %v", err)
	}
	go func() { running.response <- bodyOf(request) }()

	waitFor(t, arrived, "the request to arrive")
	return running
}

// bodyOf devuelve el cuerpo, o el error como texto.
func bodyOf(request *http.Request) string {
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err.Error()
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err.Error()
	}
	return string(body)
}

func waitFor[T any](t *testing.T, channel <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(patience):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

func TestServe_FinishesRequestsInProgressBeforeStopping(t *testing.T) {
	running := startWithSlowRequest(t, patience)

	running.stop()
	select {
	case err := <-running.stopped:
		t.Fatalf("serve() returned %v with a request in progress", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(running.release)

	if got := waitFor(t, running.response, "the response"); got != slowBody {
		t.Errorf("response = %q, want %q", got, slowBody)
	}
	if err := waitFor(t, running.stopped, "the server to stop"); err != nil {
		t.Errorf("serve() error = %v, want nil", err)
	}
}

func TestServe_DoesNotWaitForever(t *testing.T) {
	running := startWithSlowRequest(t, 50*time.Millisecond)
	defer close(running.release)

	running.stop()

	if err := waitFor(t, running.stopped, "the server to stop"); err == nil {
		t.Error("serve() error = nil, want the unfinished requests to be reported")
	}
	if got := waitFor(t, running.response, "the connection to close"); got == slowBody {
		t.Error("the unfinished request got a response, want its connection closed")
	}
}

func TestServe_ReportsAServerThatCannotStart(t *testing.T) {
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening: %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("closing listener: %v", err)
	}

	server := &http.Server{ReadHeaderTimeout: patience}
	if err := serve(t.Context(), slog.New(slog.DiscardHandler), server, listener, patience); err == nil {
		t.Error("serve() error = nil, want the listener failure")
	}
}

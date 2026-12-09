package wiretap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
	"testing"
	"time"
)

func TestCapturePreservesHalfClose(t *testing.T) {
	listen := func() *net.TCPListener {
		t.Helper()
		l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
			t.Skipf("TCP loopback unavailable: %v", err)
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		return l
	}
	backend, proxy := listen(), listen()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	backend.SetDeadline(deadline)
	upstream := make(chan error, 1)
	go func() {
		server, err := backend.AcceptTCP()
		if err != nil {
			upstream <- err
			return
		}
		defer server.Close()
		server.SetDeadline(deadline)
		request, err := io.ReadAll(server)
		if err == nil && string(request) == "request" {
			_, err = server.Write([]byte("response"))
		} else if err == nil {
			err = fmt.Errorf("unexpected request %q", request)
		}
		upstream <- err
	}()
	type outcome struct {
		trace Trace
		err   error
	}
	results := make(chan outcome, 1)
	go func() {
		trace, err := Capture(ctx, proxy, backend.Addr().String())
		results <- outcome{trace, err}
	}()

	client, err := net.DialTCP("tcp4", nil, proxy.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetDeadline(deadline)
	if _, err := client.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}
	if err := client.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	response, err := io.ReadAll(client)
	if err != nil || string(response) != "response" {
		t.Fatalf("response=%q, read error=%v", response, err)
	}
	if err := <-upstream; err != nil {
		t.Fatal(err)
	}
	result := <-results
	if result.err != nil {
		t.Fatal(result.err)
	}
	want := map[Direction]string{ClientToServer: "request", ServerToClient: "response"}
	for direction, expected := range want {
		if got := string(result.trace.Stream(direction)); got != expected {
			t.Fatalf("%s: want %q, got %q", direction, expected, got)
		}
		var eof, fin bool
		for _, event := range result.trace.Events {
			if event.Direction == direction {
				eof = eof || event.Kind == "eof"
				fin = fin || event.Kind == "fin"
			}
		}
		if !eof || !fin {
			t.Fatalf("%s: missing EOF or FIN: %+v", direction, result.trace.Events)
		}
	}
}

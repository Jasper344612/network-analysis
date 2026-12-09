package wiretap

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

type pipeListener struct {
	incoming chan net.Conn
	closed   chan struct{}
	once     sync.Once
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.incoming:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return nil }

func TestCaptureMany(t *testing.T) {
	for _, tc := range []struct {
		name string
		max  int
	}{
		{"limit", 2},
		{"cancel", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			deadline, _ := ctx.Deadline()
			listener := &pipeListener{incoming: make(chan net.Conn, 2), closed: make(chan struct{})}
			sessions := make(chan Session, 2)
			done := make(chan error, 1)
			dial := func(context.Context, string, string) (net.Conn, error) {
				relay, backend := net.Pipe()
				go func() {
					defer backend.Close()
					var input [1]byte
					if _, err := io.ReadFull(backend, input[:]); err == nil {
						backend.Write([]byte{input[0] + 'A' - 'a'})
						io.Copy(io.Discard, backend)
					}
				}()
				return relay, nil
			}
			go func() {
				done <- captureMany(ctx, listener, "upstream:443", tc.max, dial, func(session Session) {
					sessions <- session
				})
			}()

			var clients []net.Conn
			for _, request := range []byte{'a', 'b'} {
				client, accepted := net.Pipe()
				defer client.Close()
				defer accepted.Close()
				client.SetDeadline(deadline)
				clients = append(clients, client)
				listener.incoming <- accepted
				if _, err := client.Write([]byte{request}); err != nil {
					t.Fatal(err)
				}
				var response [1]byte
				if _, err := io.ReadFull(client, response[:]); err != nil || response[0] != request+'A'-'a' {
					t.Fatalf("request %q: response %q, error %v", request, response, err)
				}
			}
			// Both requests have returned while all of the connections are still open.
			if tc.max == 0 {
				select {
				case <-listener.closed:
					t.Fatal("unlimited listener closed before cancellation")
				default:
				}
				cancel()
			}
			select {
			case <-listener.closed:
			case <-time.After(5 * time.Second):
				t.Fatal("listener did not close")
			}
			if tc.max > 0 {
				for _, client := range clients {
					client.Close()
				}
			}
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("capture did not finish")
			}
			close(sessions)
			seen := make(map[int]bool)
			for session := range sessions {
				n := session.Number
				if n < 1 || n > 2 || seen[n] || session.Err != nil || session.EndedAt.Before(session.Trace.StartedAt) {
					t.Fatalf("unexpected session %+v", session)
				}
				seen[n] = true
				if request := session.Trace.Stream(ClientToServer); len(request) != 1 || request[0] != byte('a'+n-1) {
					t.Fatalf("session %d: request %q", n, request)
				}
				if response := session.Trace.Stream(ServerToClient); len(response) != 1 || response[0] != byte('A'+n-1) {
					t.Fatalf("session %d: response %q", n, response)
				}
			}
			if len(seen) != 2 {
				t.Fatalf("expected both sessions, got %v", seen)
			}
			if tc.max == 0 {
				var response [1]byte
				if _, err := clients[0].Read(response[:]); !errors.Is(err, io.EOF) {
					t.Fatalf("canceled client read returned %v", err)
				}
			}
		})
	}
}

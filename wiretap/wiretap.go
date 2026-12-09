// Package wiretap records TCP connections without terminating TLS.
package wiretap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"syscall"
	"time"
)

type Direction string

const (
	ClientToServer Direction = "c2s"
	ServerToClient Direction = "s2c"
)

type Event struct {
	Direction Direction `json:"direction"`
	TimeNS    int64     `json:"time_ns"`
	Kind      string    `json:"kind"`
	Data      []byte    `json:"data,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type Trace struct {
	Version   int       `json:"version"`
	Network   string    `json:"network,omitempty"`
	StartedAt time.Time `json:"started_at"`
	Client    string    `json:"client"`
	Target    string    `json:"target"`
	Events    []Event   `json:"events"`
}

func (t Trace) Stream(dir Direction) []byte {
	var stream []byte
	for _, event := range t.Events {
		if event.Direction == dir && event.Kind == "data" {
			stream = append(stream, event.Data...)
		}
	}
	return stream
}

func (t Trace) Save(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	return errors.Join(encoder.Encode(t), f.Close())
}

func Load(path string) (Trace, error) {
	var trace Trace
	data, err := os.ReadFile(path)
	if err != nil {
		return trace, err
	}
	if err := json.Unmarshal(data, &trace); err != nil {
		return trace, err
	}
	if trace.Version != 1 {
		return trace, fmt.Errorf("unsupported trace version %d", trace.Version)
	}
	return trace, nil
}

// Capture owns listener, accepts one connection, and returns its trace when
// both directions finish or ctx is canceled. EOF is a read event. FIN marks
// successful propagation of that half-close to the other socket.
func Capture(ctx context.Context, listener *net.TCPListener, target string) (Trace, error) {
	stopAccept := context.AfterFunc(ctx, func() { listener.Close() })
	defer stopAccept()
	defer listener.Close()

	client, err := listener.AcceptTCP()
	if err != nil {
		if ctx.Err() != nil {
			return Trace{}, ctx.Err()
		}
		return Trace{}, err
	}
	// Refuse extra sessions while this single-session trace is running.
	listener.Close()
	var dialer net.Dialer
	return relay(ctx, client, target, dialer.DialContext)
}

func relay(ctx context.Context, client net.Conn, target string, dial dialFunc) (Trace, error) {
	defer client.Close()
	start := time.Now()
	trace := Trace{Version: 1, StartedAt: start, Client: client.RemoteAddr().String(), Target: target}

	var mu sync.Mutex
	add := func(dir Direction, kind string, data []byte, err error) {
		mu.Lock()
		defer mu.Unlock()
		event := Event{Direction: dir, TimeNS: time.Since(start).Nanoseconds(), Kind: kind, Data: data}
		if err != nil {
			event.Error = err.Error()
		}
		trace.Events = append(trace.Events, event)
	}

	server, err := dial(ctx, "tcp", target)
	if err != nil {
		add(ClientToServer, "error", nil, fmt.Errorf("dial target: %w", err))
		return trace, err
	}
	defer server.Close()
	closeBoth := func() {
		client.Close()
		server.Close()
	}
	stopRelay := context.AfterFunc(ctx, closeBoth)
	defer stopRelay()

	recordError := func(dir Direction, err error) {
		switch {
		case errors.Is(err, syscall.ECONNRESET):
			add(dir, "rst", nil, err)
		case errors.Is(err, net.ErrClosed) && ctx.Err() != nil:
			add(dir, "error", nil, ctx.Err())
		case !errors.Is(err, net.ErrClosed):
			add(dir, "error", nil, err)
		}
	}
	pump := func(dir Direction, dst, src net.Conn) {
		buf := make([]byte, 32*1024)
		for {
			n, readErr := src.Read(buf)
			if n > 0 {
				add(dir, "data", append([]byte(nil), buf[:n]...), nil)
				if _, err := dst.Write(buf[:n]); err != nil {
					recordError(dir, err)
					closeBoth()
					return
				}
			}
			if readErr == nil {
				continue
			}
			if errors.Is(readErr, io.EOF) {
				add(dir, "eof", nil, nil)
				writer, ok := dst.(interface{ CloseWrite() error })
				if !ok {
					closeBoth()
					return
				}
				if err := writer.CloseWrite(); err == nil {
					add(dir, "fin", nil, nil)
				} else {
					recordError(dir, err)
					closeBoth()
				}
				return
			}
			recordError(dir, readErr)
			closeBoth()
			return
		}
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		pump(ClientToServer, server, client)
	}()
	pump(ServerToClient, client, server)
	wg.Wait()
	return trace, nil
}

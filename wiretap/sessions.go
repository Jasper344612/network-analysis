package wiretap

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"
)

type Session struct {
	Number  int // One-based, in accept order.
	EndedAt time.Time
	Trace   Trace
	Err     error
}

type dialFunc func(context.Context, string, string) (net.Conn, error)

// CaptureMany owns listener and relays accepted connections concurrently. A
// positive maxConns closes the listener after that many accepts and lets them
// finish. Zero keeps accepting until ctx is canceled. Cancellation also closes
// active relays. onSession runs concurrently as each relay finishes, including
// on a dial failure, and all callbacks complete before CaptureMany returns.
func CaptureMany(ctx context.Context, listener net.Listener, target string, maxConns int, onSession func(Session)) error {
	var dialer net.Dialer
	return captureMany(ctx, listener, target, maxConns, dialer.DialContext, onSession)
}

func captureMany(ctx context.Context, listener net.Listener, target string, maxConns int, dial dialFunc, onSession func(Session)) error {
	defer listener.Close()
	if maxConns < 0 {
		return fmt.Errorf("max connections must be nonnegative")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopAccept := context.AfterFunc(ctx, func() { listener.Close() })
	defer stopAccept()

	var wg sync.WaitGroup
	var acceptErr error
	for number := 1; ctx.Err() == nil && (maxConns == 0 || number <= maxConns); number++ {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() == nil {
				acceptErr = err
				cancel()
			}
			break
		}
		wg.Go(func() {
			trace, err := relay(ctx, client, target, dial)
			onSession(Session{Number: number, EndedAt: time.Now(), Trace: trace, Err: err})
		})
	}
	listener.Close()
	wg.Wait()
	return acceptErr
}

package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func capture(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	listen := fs.String("listen", "127.0.0.1:8443", "TCP proxy listen address")
	target := fs.String("target", "", "upstream TLS address (host:port)")
	tracePath := fs.String("trace", "trace.json", "output trace JSON path")
	profilePath := fs.String("profile", "profile.json", "output profile JSON path or - for stdout")
	keylog := fs.String("keylog", "", "optional TLS key log file")
	timeout := fs.Duration("timeout", 0, "maximum capture duration, including accept (0 = unlimited)")
	maxConns := fs.Int("max-conns", 1, "total connections to capture (0 = until interrupted)")
	outDir := fs.String("out-dir", "", "directory for numbered traces, profiles and sessions.json")
	if err := parseFlags(fs, args, 0); err != nil {
		return err
	}
	if _, _, err := net.SplitHostPort(*target); err != nil {
		return fmt.Errorf("-target must be host:port: %w", err)
	}
	if *timeout < 0 {
		return fmt.Errorf("-timeout must be nonnegative")
	}
	if *maxConns < 0 {
		return fmt.Errorf("-max-conns must be nonnegative")
	}
	if *outDir == "" && *maxConns != 1 {
		return fmt.Errorf("-out-dir is required when -max-conns is not 1")
	}
	if *outDir != "" {
		var namedOutput bool
		fs.Visit(func(f *flag.Flag) {
			namedOutput = namedOutput || f.Name == "trace" || f.Name == "profile"
		})
		if namedOutput {
			return fmt.Errorf("-out-dir cannot be combined with -trace or -profile")
		}
		if *keylog != "" && samePath(*keylog, filepath.Join(*outDir, "sessions.json")) {
			return fmt.Errorf("sessions.json and key log must use distinct paths")
		}
		if err := os.MkdirAll(*outDir, 0700); err != nil {
			return err
		}
	} else if *profilePath != "-" && samePath(*tracePath, *profilePath) || *keylog != "" &&
		(samePath(*keylog, *tracePath) || *profilePath != "-" && samePath(*keylog, *profilePath)) {
		return fmt.Errorf("trace, profile and key log must use distinct paths")
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	addr, err := net.ResolveTCPAddr("tcp", *listen)
	if err != nil {
		return err
	}
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "listening on %s → %s\n", listener.Addr(), *target)
	if *outDir != "" {
		return captureToDirectory(ctx, *outDir, *keylog, func(onSession func(wiretap.Session)) error {
			return wiretap.CaptureMany(ctx, listener, *target, *maxConns, onSession)
		})
	}
	trace, captureErr := wiretap.Capture(ctx, listener, *target)
	if trace.Version == 0 {
		return captureErr
	}
	if err := trace.Save(*tracePath); err != nil {
		return errors.Join(captureErr, err)
	}
	log, err := loadKeys(*keylog)
	if err != nil {
		return errors.Join(captureErr, err)
	}
	return errors.Join(captureErr, writeJSON(*profilePath, diff.Inspect(trace, log)))
}

type sessionEntry struct {
	Number            int       `json:"number"`
	StartedAt         time.Time `json:"started_at"`
	EndedAt           time.Time `json:"ended_at"`
	Trace             string    `json:"trace,omitempty"`
	Profile           string    `json:"profile,omitempty"`
	TLSDecryptionFull bool      `json:"tls_decryption_full"`
	ALPN              string    `json:"alpn"`
	H2Frames          int       `json:"h2_frames"`
	HasHTTPRequest    bool      `json:"has_http_request"`
}

func captureToDirectory(ctx context.Context, outDir, keylog string, collect func(func(wiretap.Session)) error) error {
	entries := []sessionEntry{}
	var mu sync.Mutex
	var errs []error
	acceptErr := collect(func(session wiretap.Session) {
		entry := sessionEntry{Number: session.Number, StartedAt: session.Trace.StartedAt, EndedAt: session.EndedAt}
		name := fmt.Sprintf("conn-%03d.trace.json", session.Number)
		path := filepath.Join(outDir, name)
		var saveErr error
		if keylog != "" && samePath(path, keylog) {
			saveErr = fmt.Errorf("%s and key log must use distinct paths", name)
		} else if saveErr = session.Trace.Save(path); saveErr == nil {
			entry.Trace = name
		}
		mu.Lock()
		defer mu.Unlock()
		entries = append(entries, entry)
		if saveErr != nil {
			errs = append(errs, saveErr)
		}
		if session.Err != nil && (ctx.Err() == nil || !errors.Is(session.Err, ctx.Err())) {
			errs = append(errs, fmt.Errorf("conn-%03d: %w", session.Number, session.Err))
		}
	})
	slices.SortFunc(entries, func(a, b sessionEntry) int { return cmp.Compare(a.Number, b.Number) })

	// Keep completed traces on disk so an unlimited run only holds active
	// connections in memory. Read the browser's shared key log once at exit.
	if len(entries) != 0 {
		log, err := loadKeys(keylog)
		if err != nil {
			errs = append(errs, err)
		}
		for i := range entries {
			entry := &entries[i]
			if entry.Trace == "" {
				continue
			}
			if err := entry.writeProfile(outDir, keylog, log); err != nil {
				errs = append(errs, fmt.Errorf("conn-%03d: %w", entry.Number, err))
			}
		}
	}
	return errors.Join(append(errs, acceptErr, writeJSON(filepath.Join(outDir, "sessions.json"), entries))...)
}

func (entry *sessionEntry) writeProfile(outDir, keylog string, log tlsinspect.KeyLog) error {
	name := fmt.Sprintf("conn-%03d.profile.json", entry.Number)
	path := filepath.Join(outDir, name)
	if keylog != "" && samePath(path, keylog) {
		return fmt.Errorf("%s and key log must use distinct paths", name)
	}
	trace, err := wiretap.Load(filepath.Join(outDir, entry.Trace))
	if err != nil {
		return err
	}
	profile := diff.Inspect(trace, log)
	entry.summarize(profile)
	if err := writeJSON(path, profile); err != nil {
		return err
	}
	entry.Profile = name
	return nil
}

func (entry *sessionEntry) summarize(profile diff.Profile) {
	entry.TLSDecryptionFull = profile.TLS.DecryptionStatus == tlsinspect.DecryptionFull
	entry.ALPN = profile.TLS.NegotiatedALPN
	if h2 := profile.H2; h2 != nil {
		entry.H2Frames = len(h2.ClientToServer.Frames) + len(h2.ServerToClient.Frames)
		for _, frame := range h2.ClientToServer.Frames {
			if frame.Type != "HEADERS" || frame.Incomplete || frame.Error != "" {
				continue
			}
			for _, header := range frame.Headers {
				if header.Name == ":method" && header.Value != "" {
					entry.HasHTTPRequest = true
					return
				}
			}
		}
		return
	}
	switch entry.ALPN {
	case "", "http/1.0", "http/1.1":
		plaintext := profile.TLS.ClientToServer.ApplicationData
		request, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(plaintext)))
		entry.HasHTTPRequest = err == nil && request.ProtoMajor == 1
	}
}

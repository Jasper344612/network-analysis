package main

import (
	"context"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/probe"
)

type probeFlags struct {
	cases, out              string
	timeout, idle, longIdle time.Duration
	parallel                int
}

func addProbeFlags(fs *flag.FlagSet) *probeFlags {
	p := new(probeFlags)
	fs.StringVar(&p.cases, "cases", "", "comma-separated case IDs (default all)")
	fs.DurationVar(&p.timeout, "timeout", probe.DefaultTimeout, "maximum duration per connected probe")
	fs.DurationVar(&p.idle, "idle-timeout", probe.DefaultIdleTimeout, "observation window after reaching the case phase")
	fs.DurationVar(&p.longIdle, "long-idle-timeout", 0, "enable long_idle_after_h2 with this observation window")
	fs.IntVar(&p.parallel, "parallel", 1, "maximum concurrent cases")
	fs.StringVar(&p.out, "out", "-", "output profile JSON path or - for stdout")
	return p
}

func (p *probeFlags) validate() error {
	if p.timeout <= 0 || p.idle <= 0 || p.parallel <= 0 {
		return fmt.Errorf("-timeout, -idle-timeout and -parallel must be positive")
	}
	if p.longIdle < 0 || p.longIdle > time.Duration(1<<63-1)-p.timeout {
		return fmt.Errorf("-long-idle-timeout must be nonnegative and fit with -timeout")
	}
	return nil
}

func probeServer(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("probe-server", flag.ContinueOnError)
	p := addProbeFlags(fs)
	target := fs.String("target", "", "TLS address to probe (host:port)")
	name := fs.String("server-name", "", "DNS name for SNI (default target hostname, or localhost for an IP target)")
	if err := parseFlags(fs, args, 0); err != nil {
		return err
	}
	if err := p.validate(); err != nil {
		return err
	}
	host, port, err := net.SplitHostPort(*target)
	if err != nil || host == "" || port == "" {
		return fmt.Errorf("-target must be host:port")
	}
	results, err := probe.RunServerWithOptions(ctx, *target, probe.ServerOptions{
		ServerName: *name, Cases: p.cases, Timeout: p.timeout, IdleTimeout: p.idle, Parallel: p.parallel, LongIdleTimeout: p.longIdle,
	})
	if err != nil {
		return err
	}
	return writeJSON(p.out, diff.Profile{Version: diff.ProfileVersion, Probes: results})
}

type listenProbe func(context.Context, string, string) (net.Listener, error)
type dialProbe func(context.Context, string, string) (net.Conn, error)

func probeClient(ctx context.Context, args []string) error {
	return probeClientWithNetwork(ctx, args, (&net.ListenConfig{}).Listen, (&net.Dialer{}).DialContext, os.Stderr)
}

func probeClientWithNetwork(ctx context.Context, args []string, listen listenProbe, dial dialProbe, notices io.Writer) error {
	fs := flag.NewFlagSet("probe-client", flag.ContinueOnError)
	p := addProbeFlags(fs)
	addr := fs.String("listen", "127.0.0.1:0", "local host:port (port for the first case; later cases use fresh ports)")
	driver := fs.String("driver", "external", "external, go-std or utls-chrome")
	accept := fs.Duration("accept-timeout", 45*time.Second, "maximum wait for a connection per external case")
	if err := parseFlags(fs, args, 0); err != nil {
		return err
	}
	if err := p.validate(); err != nil {
		return err
	}
	if *accept <= 0 {
		return fmt.Errorf("-accept-timeout must be positive")
	}
	if *driver != "external" && *driver != "go-std" && *driver != "utls-chrome" {
		return fmt.Errorf("unknown -driver %q", *driver)
	}
	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		return fmt.Errorf("-listen must be host:port: %w", err)
	}
	name := host
	if ip := net.ParseIP(name); name == "" || ip != nil && (ip.IsUnspecified() || ip.Equal(net.IPv4(127, 0, 0, 1)) || ip.Equal(net.IPv6loopback)) {
		name = "localhost"
	}
	suite, err := probe.NewClientSuiteWithLongIdle(name, p.longIdle)
	if err != nil {
		return err
	}
	cases, err := probe.SelectCases(suite.Cases, p.cases)
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(suite.CAPEM)

	first, err := listen(ctx, "tcp", *addr)
	if err != nil {
		return err
	}
	defer first.Close()
	if *driver == "external" {
		dir, err := os.MkdirTemp("", "ctls-probe-ca-*")
		if err != nil {
			return err
		}
		path := filepath.Join(dir, "ca.pem")
		if err := os.WriteFile(path, suite.CAPEM, 0600); err != nil {
			os.Remove(dir)
			return err
		}
		fmt.Fprintf(notices, "Test CA: %s\n", path)
	}

	results, errs := make([]probe.Result, len(cases)), make([]error, len(cases))
	var workers sync.WaitGroup
	var noticeLock sync.Mutex
	jobs := make(chan int)
	for range min(p.parallel, len(cases)) {
		workers.Go(func() {
			for i := range jobs {
				listener := first
				if i != 0 {
					listener, errs[i] = listen(ctx, "tcp", net.JoinHostPort(host, "0"))
					if errs[i] != nil {
						continue
					}
				}
				if *driver == "external" {
					_, port, err := net.SplitHostPort(listener.Addr().String())
					if err != nil {
						listener.Close()
						errs[i] = err
						continue
					}
					noticeLock.Lock()
					fmt.Fprintf(notices, "%s  https://%s/\n", cases[i].Name, net.JoinHostPort(name, port))
					noticeLock.Unlock()
				}
				results[i], errs[i] = runClientProbe(ctx, listener, cases[i], *driver, name, roots, *p, *accept, dial)
			}
		})
	}
schedule:
	for i := range cases {
		if ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
			break schedule
		case jobs <- i:
		}
	}
	close(jobs)
	workers.Wait()
	var finished []probe.Result
	for _, r := range results {
		if r.CaseID != "" {
			finished = append(finished, r)
		}
	}
	return errors.Join(errors.Join(errs...), writeJSON(p.out, diff.Profile{Version: diff.ProfileVersion, Probes: finished}))
}

func runClientProbe(ctx context.Context, listener net.Listener, test probe.ClientCase, driver, name string, roots *x509.CertPool, p probeFlags, wait time.Duration, dial dialProbe) (probe.Result, error) {
	defer listener.Close()
	acceptTimeout := wait
	if driver != "external" {
		acceptTimeout = p.timeout
	}
	acceptCtx, cancelAccept := context.WithTimeout(ctx, acceptTimeout)
	stopAccept := context.AfterFunc(acceptCtx, func() { listener.Close() })
	defer cancelAccept()
	defer stopAccept()
	start := time.Now()

	// Connect before handing the connection to the HTTP/2 driver so a dial
	// failure returns immediately and never waits for an unrelated accept.
	var driverConn net.Conn
	if driver != "external" {
		var err error
		address := listener.Addr()
		target := address.String()
		if tcp, ok := address.(*net.TCPAddr); ok && tcp.IP.IsUnspecified() {
			loopback := net.IPv6loopback
			if tcp.IP.To4() != nil {
				loopback = net.IPv4(127, 0, 0, 1)
			}
			target = (&net.TCPAddr{IP: loopback, Port: tcp.Port}).String()
		}
		driverConn, err = dial(acceptCtx, address.Network(), target)
		if err != nil {
			return probe.Result{}, fmt.Errorf("%s driver connection: %w", test.Name, err)
		}
		defer driverConn.Close()
	}
	conn, err := listener.Accept()
	stopAccept()
	if err != nil {
		if acceptCtx.Err() == nil {
			return probe.Result{}, fmt.Errorf("%s accept: %w", test.Name, err)
		}
		outcome := "canceled"
		timedOut := errors.Is(acceptCtx.Err(), context.DeadlineExceeded)
		if timedOut {
			outcome = "accept_timeout"
		}
		return probe.Result{Role: probe.RoleClient, CaseID: test.Name, Name: test.Name, Phase: test.Phase,
			Close: outcome, TCPEnd: "unobserved", ObservationTimeout: timedOut, ElapsedNS: time.Since(start).Nanoseconds()}, nil
	}
	listener.Close()
	cancelAccept()

	longIdle := test.LongIdleTimeout
	if driverConn == nil {
		return probe.RunClientWithTimeouts(ctx, conn, test, p.timeout, p.idle), nil
	}

	driverCtx, cancelDriver := context.WithTimeout(ctx, p.timeout+longIdle)
	defer cancelDriver()
	done := make(chan error, 1)
	go func() {
		defer driverConn.Close()
		done <- driveClient(driverCtx, driverConn, driver, name, roots, test.Name == "h2_server_unsolicited_ping_ack" || longIdle > 0)
	}()
	result := probe.RunClientWithTimeouts(ctx, conn, test, p.timeout, p.idle)
	cancelDriver()
	driverErr := <-done
	if test.Name == "valid_server_tls13_h2" && driverErr != nil {
		return result, fmt.Errorf("%s driver baseline: %w", driver, driverErr)
	}
	return result, nil
}

func driveClient(ctx context.Context, raw net.Conn, driver, name string, roots *x509.CertPool, linger bool) error {
	if deadline, ok := ctx.Deadline(); ok {
		raw.SetDeadline(deadline)
	}
	stop := context.AfterFunc(ctx, func() { raw.SetDeadline(time.Now()) })
	defer stop()
	h2, err := newH2Client(ctx, raw, roots, nil, name, driver == "utls-chrome")
	if err != nil {
		return err
	}
	defer h2.Close()
	authority := name
	if ip := net.ParseIP(name); ip != nil && ip.To4() == nil {
		authority = "[" + name + "]"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+authority+"/", nil)
	if err != nil {
		return err
	}
	resp, err := h2.RoundTrip(req)
	if err != nil {
		// Let the probe observe whether HTTP/2 itself closes the connection
		// (GOAWAY/drain) or only returns an error for this request (RST_STREAM).
		<-ctx.Done()
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	if err == nil && resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	if err == nil && linger {
		<-ctx.Done()
	}
	return err
}

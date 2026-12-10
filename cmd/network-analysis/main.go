package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "network-analysis:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	const usage = "usage: network-analysis <capture|inspect|probe-server|probe-client|aggregate|diff|self-check|demo-baseline> [flags]"
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprintln(os.Stderr, usage)
		return nil
	}
	switch args[0] {
	case "capture":
		return capture(ctx, args[1:])
	case "inspect":
		return inspectContext(ctx, args[1:])
	case "probe-server":
		return probeServer(ctx, args[1:])
	case "probe-client":
		return probeClient(ctx, args[1:])
	case "aggregate":
		return aggregate(args[1:])
	case "self-check":
		return selfCheck(args[1:])
	case "diff":
		return compareContext(ctx, args[1:])
	case "demo-baseline":
		return demo(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func parseFlags(fs *flag.FlagSet, args []string, count int) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != count {
		return fmt.Errorf("%s expects %d positional arguments, got %d", fs.Name(), count, fs.NArg())
	}
	return nil
}

func samePath(a, b string) bool {
	left, err := filepath.Abs(a)
	if err != nil {
		return false
	}
	right, err := filepath.Abs(b)
	if err != nil {
		return false
	}
	if left == right {
		return true
	}
	first, err1 := os.Stat(left)
	second, err2 := os.Stat(right)
	return err1 == nil && err2 == nil && os.SameFile(first, second)
}

func inspectContext(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	tracePath := fs.String("trace", "", "input trace JSON path")
	keylog := fs.String("keylog", "", "optional TLS key log file")
	network := fs.String("network", "auto", "trace network (auto, tcp, udp)")
	h3Streams := fs.String("h3-streams", "", "optional JSON array of already decrypted HTTP/3 streams")
	out := fs.String("out", "-", "output profile JSON path or - for stdout")
	if err := parseFlags(fs, args, 0); err != nil {
		return err
	}
	if *tracePath == "" {
		return fmt.Errorf("-trace is required")
	}
	if *out != "-" && (samePath(*out, *tracePath) || *keylog != "" && samePath(*out, *keylog) || *h3Streams != "" && samePath(*out, *h3Streams)) {
		return fmt.Errorf("output must use a different path from the inputs")
	}
	trace, err := wiretap.Load(*tracePath)
	if err != nil {
		return err
	}
	selected, err := traceNetwork(*network, trace.Network)
	if err != nil {
		return err
	}
	if selected == "udp" {
		if *keylog != "" {
			return fmt.Errorf("UDP inspection takes -h3-streams for HTTP/3 plaintext")
		}
		var streams []ext.ApplicationStream
		if *h3Streams != "" {
			content, err := os.ReadFile(*h3Streams)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(content, &streams); err != nil {
				return err
			}
		}
		p, err := diff.InspectQUIC(ctx, ext.ProtocolTrace{Network: "udp", Trace: trace, ApplicationStreams: streams})
		if err != nil {
			return err
		}
		return writeJSON(*out, p)
	}
	if *h3Streams != "" {
		return fmt.Errorf("-h3-streams requires a UDP trace")
	}
	log, err := loadKeys(*keylog)
	if err != nil {
		return err
	}
	return writeJSON(*out, diff.Inspect(trace, log))
}

func compareContext(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	format := fs.String("format", "md", "output format (md or json)")
	mode := fs.String("mode", string(diff.ModeFull), "comparison mode (full, shallow, handshake, external)")
	network := fs.String("network", "auto", "network for raw trace inputs (auto, tcp, udp)")
	out := fs.String("out", "-", "output path or - for stdout")
	distribution := fs.Bool("distribution", false, "compare value distributions of two aggregated baselines")
	probeTiming := fs.Bool("probe-timing", false, "include measured probe latency in comparisons")
	timing := fs.Bool("timing", true, "include structured timing and traffic shape")
	tolerance := fs.Float64("timing-tolerance-ms", diff.DefaultTimingToleranceMS, "absolute tolerance in milliseconds for time measurements")
	if err := parseFlags(fs, args, 2); err != nil {
		return err
	}
	if *format != "md" && *format != "json" {
		return fmt.Errorf("unknown format %q", *format)
	}
	a, b := fs.Arg(0), fs.Arg(1)
	if *out != "-" && (samePath(*out, a) || samePath(*out, b)) {
		return fmt.Errorf("output must use a different path from the profiles")
	}
	left, err := loadComparisonInput(ctx, a, *network)
	if err != nil {
		return fmt.Errorf("%s: %w", a, err)
	}
	right, err := loadComparisonInput(ctx, b, *network)
	if err != nil {
		return fmt.Errorf("%s: %w", b, err)
	}
	report, err := diff.Compare(left, right, diff.Options{Mode: diff.Mode(*mode), IncludeDistributions: *distribution, IncludeProbeTiming: *probeTiming, DisableTiming: !*timing, TimingToleranceMS: *tolerance})
	if err != nil {
		return err
	}
	if *format == "json" {
		return writeJSON(*out, report)
	}
	return writeOutput(*out, []byte(report.Markdown(a, b)))
}

func traceNetwork(flag, trace string) (string, error) {
	if flag == "auto" {
		flag = trace
		if flag == "" {
			flag = "tcp"
		}
	}
	if flag != "tcp" && flag != "udp" {
		return "", fmt.Errorf("unsupported network %q (want tcp or udp)", flag)
	}
	return flag, nil
}

func loadComparisonInput(ctx context.Context, path, network string) (diff.Profile, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return diff.Profile{}, err
	}
	var input struct {
		Network string          `json:"network"`
		Events  json.RawMessage `json:"events"`
	}
	if err := json.Unmarshal(content, &input); err != nil {
		return diff.Profile{}, err
	}
	if input.Events == nil {
		return diff.LoadProfile(path)
	}
	selected, err := traceNetwork(network, input.Network)
	if err != nil {
		return diff.Profile{}, err
	}
	trace, err := wiretap.Load(path)
	if err != nil {
		return diff.Profile{}, err
	}
	if selected == "udp" {
		return diff.InspectQUIC(ctx, ext.ProtocolTrace{Network: "udp", Trace: trace})
	}
	return diff.Inspect(trace, nil), nil
}

func loadKeys(path string) (tlsinspect.KeyLog, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return tlsinspect.ParseKeyLog(f)
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeOutput(path, append(data, '\n'))
}

func writeOutput(path string, data []byte) error {
	if path == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0600)
}

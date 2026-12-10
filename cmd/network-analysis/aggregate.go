package main

import (
	"flag"
	"fmt"

	"github.com/Jasper344612/network-analysis/diff"
)

func aggregate(args []string) error {
	fs := flag.NewFlagSet("aggregate", flag.ContinueOnError)
	out := fs.String("out", "-", "output baseline profile JSON path or - for stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("aggregate expects one or more input profiles")
	}
	profiles, err := loadSampleProfiles(fs.Args(), *out)
	if err != nil {
		return err
	}
	baseline, err := diff.Aggregate(profiles)
	if err != nil {
		return err
	}
	return writeJSON(*out, baseline)
}

func selfCheck(args []string) error {
	fs := flag.NewFlagSet("self-check", flag.ContinueOnError)
	out := fs.String("out", "-", "output JSON report path or - for stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	profiles, err := loadSampleProfiles(fs.Args(), *out)
	if err != nil {
		return err
	}
	report, err := diff.SelfCheck(profiles)
	if err != nil {
		return err
	}
	if err := writeJSON(*out, report); err != nil {
		return err
	}
	if !report.Passed {
		return fmt.Errorf("self-check found differences between odd and even samples")
	}
	return nil
}

func loadSampleProfiles(paths []string, out string) ([]diff.Profile, error) {
	var profiles []diff.Profile
	for _, path := range paths {
		if out != "-" && samePath(out, path) {
			return nil, fmt.Errorf("output must use a different path from the input profiles")
		}
		p, err := diff.LoadProfile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}

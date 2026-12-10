package cli

import (
	"context"
	"fmt"
	"time"
)

func (a *app) cmdUsage(args []string) int {
	fs := newFlagSet("usage", a.stderr)
	var uo usageOptions
	uo.register(fs)
	configPath := fs.String("config", "", "config file path")
	jsonOut := fs.Bool("json", false, "print the raw snapshot as JSON")
	quiet := fs.Bool("quiet", false, "print nothing; only set the exit code")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := a.loadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(a.stderr, "opencode-ci usage: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), uo.timeout+5*time.Second)
	defer cancel()

	res, err := a.loadUsage(ctx, cfg, uo)
	if err != nil {
		fmt.Fprintf(a.stderr, "opencode-ci usage: %v\n", err)
		return 1
	}
	if *quiet {
		return 0
	}
	if *jsonOut {
		return exitOnErr(writeJSON(a.stdout, res.snap), a.stderr)
	}
	fmt.Fprint(a.stdout, humanUsage(res.snap))
	if res.source != "" {
		fmt.Fprintf(a.stderr, "opencode-ci: key source: %s\n", res.source)
	}
	return 0
}

package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"

	"github.com/Anubisx404/Extent/internal/dashboard"
)

type dashboardOptions struct {
	Host string
	Port int
	Open bool
}

func newDashboardFlagSet(o *dashboardOptions) *flag.FlagSet {
	fs := flag.NewFlagSet("dashboard", flag.ContinueOnError)
	fs.StringVar(&o.Host, "host", "127.0.0.1", "bind host for the dashboard HTTP server")
	fs.IntVar(&o.Port, "port", 4174, "TCP port for the dashboard HTTP server")
	fs.BoolVar(&o.Open, "open", true, "open the dashboard in the default browser")
	return fs
}

func runDashboard(args []string) error {
	var o dashboardOptions
	fs := newDashboardFlagSet(&o)
	if help, err := parseFlags(fs, args); help || err != nil {
		return err
	}
	if err := validatePositional("dashboard", fs.Args(), 1); err != nil {
		return err
	}
	if o.Port < 0 || o.Port > 65535 {
		return usageError("--port must be between 0 and 65535")
	}
	root := firstArgOrDot(fs.Args())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return dashboard.Serve(ctx, dashboard.Options{
		Repo: root,
		Host: o.Host,
		Port: o.Port,
		Open: o.Open,
	})
}

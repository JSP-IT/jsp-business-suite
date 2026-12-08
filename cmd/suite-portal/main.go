// Command suite-portal is the JSP-IT Business Suite dashboard.
//
//	suite-portal serve         run the dashboard (the default)
//	suite-portal healthcheck   exit 0 when the local server answers, for container health checks
//	suite-portal init [flags]  print a new .env file with fresh secrets
//	suite-portal version       print the version
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
	_ "time/tzdata" // time zones without relying on the image

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/envinit"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
	"github.com/JSP-IT/jsp-business-suite/internal/summary"
	"github.com/JSP-IT/jsp-business-suite/internal/web"
)

var version = "dev"

func main() {
	cmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "healthcheck":
		err = healthcheck()
	case "init":
		err = initEnv(args, os.Stdout, os.Stderr)
	case "env-update":
		err = updateEnv(args, os.Stdin, os.Stdout, os.Stderr)
	case "version", "--version", "-v":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q (use serve, healthcheck, init, env-update or version)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "suite-portal:", err)
		os.Exit(1)
	}
}

func logger(level string) *slog.Logger {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err != nil {
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: l}))
}

func serve() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("settings:\n%w", err)
	}
	log := logger(cfg.LogLevel)
	httpClient := &http.Client{Timeout: 15 * time.Second}
	provider := &auth.Provider{Issuer: cfg.Issuer, ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret,
		RedirectURL: cfg.PublicURL + "/auth/oidc/callback", HTTPClient: httpClient}
	sessions := auth.NewStore(cfg.SessionIdle, cfg.SessionMax)
	st, err := store.Open(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("database %s: %w", cfg.DatabasePath, err)
	}
	defer st.Close()
	srv, err := web.New(cfg, provider, sessions, &summary.Client{HTTP: httpClient, Timeout: 4 * time.Second},
		&feed.Client{HTTP: httpClient, Timeout: 4 * time.Second}, &demo.Client{HTTP: httpClient},
		&feed.Client{HTTP: httpClient, Timeout: 5 * time.Second}, st, log, version)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				sessions.Sweep()
			}
		}
	}()
	hs := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	errc := make(chan error, 1)
	go func() { errc <- hs.ListenAndServe() }()
	log.Info("suite portal started", "addr", hs.Addr, "version", version, "modules", len(cfg.Modules))
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := hs.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func healthcheck() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	c := &http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func initEnv(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o envinit.Options
	fs.StringVar(&o.Domain, "domain", "localhost", "base domain; the apps get sub-domains of it")
	fs.IntVar(&o.Port, "port", 0, "public port (default 8480, or 443 with -https)")
	fs.BoolVar(&o.HTTPS, "https", false, "serve over HTTPS with automatic certificates (needs public DNS)")
	fs.StringVar(&o.AdminEmail, "admin-email", "", "email of the first suite administrator (default admin@example.com for localhost)")
	fs.StringVar(&o.Language, "language", "fi", "default language: fi or en")
	fs.StringVar(&o.Organization, "organization", "", "organization name shown in the dashboard header")
	fs.StringVar(&o.TimeZone, "time-zone", "Europe/Helsinki", "time zone that defines \"today\" on the dashboard")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	return envinit.Write(stdout, o, time.Now())
}

// updateEnv reads an existing .env on stdin and writes the settings it lacks, to be appended to it.
func updateEnv(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) > 0 {
		return fmt.Errorf("unexpected arguments: %v (env-update reads .env on stdin)", args)
	}
	n, err := envinit.Update(stdin, stdout, time.Now())
	if err != nil {
		return err
	}
	if n == 0 {
		fmt.Fprintln(stderr, "suite-portal: .env has every setting; nothing to add")
	} else {
		fmt.Fprintf(stderr, "suite-portal: %d settings to add\n", n)
	}
	return nil
}

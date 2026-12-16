package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/knnedy/daraja-local/internal/access"
	"github.com/knnedy/daraja-local/internal/b2b"
	"github.com/knnedy/daraja-local/internal/b2c"
	"github.com/knnedy/daraja-local/internal/c2b"
	"github.com/knnedy/daraja-local/internal/config"
	"github.com/knnedy/daraja-local/internal/delivery"
	"github.com/knnedy/daraja-local/internal/handler"
	"github.com/knnedy/daraja-local/internal/initiator"
	"github.com/knnedy/daraja-local/internal/ledger"
	"github.com/knnedy/daraja-local/internal/lifecycle"
	"github.com/knnedy/daraja-local/internal/network"
	"github.com/knnedy/daraja-local/internal/project"
	"github.com/knnedy/daraja-local/internal/repository"
	"github.com/knnedy/daraja-local/internal/requestlog"
	"github.com/knnedy/daraja-local/internal/router"
	"github.com/knnedy/daraja-local/internal/selfupdate"
	"github.com/knnedy/daraja-local/internal/stk"
	"github.com/knnedy/daraja-local/internal/token"
)

const deliveryGrace = 10 * time.Second

// initiatorAPIDelay stands in for the seconds Safaricom takes to post the result
// of a B2C payment, Transaction Status query or Reversal.
const initiatorAPIDelay = 2 * time.Second

func main() {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		os.Exit(runCommand(os.Args[1], os.Args[2:]))
	}
	o, code, ok := parseFlags(os.Args[1:], os.Stderr)
	if !ok {
		os.Exit(code)
	}
	if o.version {
		fmt.Println("daraja-local version " + Version)
		return
	}
	if err := run(o); err != nil {
		slog.Error("daraja-local: fatal", "error", err)
		notifyFromMenu("Daraja Local did not start", err.Error())
		os.Exit(1)
	}
}

func runCommand(name string, args []string) int {
	switch name {
	case "version":
		fmt.Println("daraja-local version " + Version)
	case "update":
		return runUpdate(context.Background(), os.Stdout, selfupdate.GitHub())
	case "quit":
		return runQuit(context.Background(), os.Stdout, args)
	case "uninstall":
		exe, err := executable()
		if err != nil {
			fmt.Fprintln(os.Stderr, "daraja-local:", err)
			return 1
		}
		dataDir, err := config.ResolveDataDir("")
		if err != nil {
			fmt.Fprintln(os.Stderr, "daraja-local:", err)
			return 1
		}
		return runUninstall(uninstaller{in: os.Stdin, out: os.Stdout, exe: exe, dataDir: dataDir, removeExe: removeExe, underSudo: underSudo()})
	case "add-launcher": // install.sh runs it; not in the usage text
		return runAddLauncher(os.Stdout)
	case "help":
		_, code, _ := parseFlags([]string{"-h"}, os.Stdout)
		return code
	default:
		fmt.Fprintf(os.Stderr, "daraja-local: unknown command %q (commands: quit, update, uninstall, version)\n", name)
		return 2
	}
	return 0
}

func run(o options) error {
	exe, exeErr := executable() // now: an update moves the running file aside
	if exeErr == nil {
		selfupdate.Cleanup(exe)
	}
	again := wasRestarted()
	refreshLauncher()
	menu := os.Getenv(fromMenu) != ""

	open := (o.browser || menu) && !again

	// A copy updated from before the token restarts once without one; its open tab can't get back in.
	dataDir, dirErr := config.ResolveDataDir(o.dataDir)
	newToken := dirErr == nil && access.ReadToken(dataDir) == ""

	// Already running: show that one rather than start a second on the same data.
	if dirErr == nil && !again && !o.expose {
		if addr := preferredAddr(o.port); runningAt(context.Background(), addr, dataDir) {
			fmt.Println("Daraja Local is already running at http://" + addr)
			if open {
				openBrowser(addr, tokenLink("http://"+addr+"/", access.ReadToken(dataDir)))
			}
			return nil
		}
	}

	cfg, err := config.Load(config.Flags{Port: o.port, DataDir: o.dataDir, Host: o.host, Expose: o.expose, TLSCert: o.tlsCert, TLSKey: o.tlsKey})
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := repository.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	staticFS, err := fs.Sub(staticFiles, "out")
	if err != nil {
		return fmt.Errorf("prepare static assets: %w", err)
	}

	projectSvc := project.NewProjects(db)
	settingsSvc := project.NewSettings(db)
	tokenSvc := token.NewIssuer(db)
	deliverer := delivery.New(delivery.NewHTTPPoster(), delivery.LinearBackoff)
	requestLog := requestlog.New(db)
	initiators := initiator.New(db)
	transactions := ledger.New(db, requestLog, deliverer, initiators, initiatorAPIDelay)
	stkSessions := stk.NewLifecycle(db, requestLog, deliverer, stk.SystemClock(), transactions)
	c2bFlow := c2b.NewFlow(db, requestLog, deliverer, transactions)
	b2cPayouts := b2c.NewPayouts(db, requestLog, deliverer, initiators, transactions, initiatorAPIDelay)
	b2bPayments := b2b.New(db, requestLog, deliverer, initiators, transactions, initiatorAPIDelay)
	var app *lifecycle.Manager
	var appAPI handler.App // stays a nil interface without a manager
	if !cfg.IsDev && exeErr == nil {
		app = lifecycle.New(lifecycle.Options{Version: Version, Exe: exe, File: filepath.Join(cfg.DataDir, "updates.json"), Updater: selfupdate.GitHub()})
		appAPI = app
	}
	guard := access.Options{Token: cfg.Token, Expose: cfg.Expose, TLS: cfg.TLS != nil, Addr: cfg.Addr(), IsDev: cfg.IsDev}
	r := router.New(projectSvc, settingsSvc, tokenSvc, stkSessions, c2bFlow, requestLog, initiators, b2cPayouts, transactions, transactions, b2bPayments, appAPI, Version, staticFS, guard)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      r,
		TLSConfig:    cfg.TLS,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if app != nil {
		go func() { <-app.Done(); stop() }() // Quit or an update from the dashboard
	}

	serveErr := make(chan error, 1)
	if again && newToken && cfg.Token != "" && !cfg.Expose {
		open = o.browser || menu
	}
	link := tokenLink(cfg.URL("/"), cfg.Token)
	if open {
		go openBrowser(net.JoinHostPort(dialHost(cfg.Host), strconv.Itoa(cfg.Port)), browserLink(cfg, link))
	}
	go func() {
		printBanner(cfg, link)
		if err := serve(srv, cfg); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
	case <-ctx.Done():
		slog.Info("daraja-local shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		finishDeliveries(stkSessions.Wait, c2bFlow.Wait, b2cPayouts.Wait, transactions.Wait, b2bPayments.Wait)
	}

	if app != nil && app.Restarting() {
		fmt.Println("Daraja Local updated; restarting")
		db.Close()
		if err := restart(exe); err != nil {
			return fmt.Errorf("restart: %w; start daraja-local again", err)
		}
	}
	return nil
}

// serve listens on cfg's address; with TLS the same port also answers plain HTTP, for apps.
func serve(srv *http.Server, cfg *config.Config) error {
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	if cfg.TLS != nil {
		cfg.TLS.NextProtos = []string{"http/1.1"} // each connection is wrapped by hand, so HTTP/2 isn't set up
		ln = network.Mixed(ln, cfg.TLS)
	}
	return srv.Serve(ln)
}

// dialHost is the address this machine reaches a listener on: a wildcard host means loopback.
func dialHost(host string) string {
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		return "127.0.0.1"
	}
	return host
}

// browserLink is what this machine's browser opens: the token link, on loopback for a wildcard host.
func browserLink(cfg *config.Config, link string) string {
	return strings.Replace(link, cfg.Addr(), net.JoinHostPort(dialHost(cfg.Host), strconv.Itoa(cfg.Port)), 1)
}

// preferredAddr is where a running copy would listen: the pinned port, or the default.
func preferredAddr(flag string) string {
	port := strconv.Itoa(config.DefaultPort)
	if p, _ := config.PinnedPort(flag); p != "" {
		port = p
	}
	return "127.0.0.1:" + port
}

// finishDeliveries lets callbacks already being delivered finish, for up to
// deliveryGrace, so their request log entries are written before exit.
func finishDeliveries(waits ...func()) {
	done := make(chan struct{})
	go func() {
		for _, wait := range waits {
			wait()
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(deliveryGrace):
		slog.Warn("daraja-local: exiting with callback deliveries still in flight")
	}
}

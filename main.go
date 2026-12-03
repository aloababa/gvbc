package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/aloababa/gvbc/internal/tui"
	"github.com/aloababa/gvbc/internal/web"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := start(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintf(os.Stderr, "run: %s\n", err)
		os.Exit(1)
	}
}

// start keeps the existing TUI command and flags as the default entry point.
func start(args []string) error {
	if len(args) > 0 && args[0] == "web" {
		return runWeb(args[1:])
	}
	flags := flag.NewFlagSet("gvbc", flag.ContinueOnError)
	fps := flags.Int("fps", 60, "The max fps at which the renderer should run (min 1, max 120)")
	debug := flags.Bool("debug", false, "Enable debug to log file")
	debugLogFile := flags.String("log-file", "debug.log", "The path to debug log file")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: gvbc [TUI flags]\n       gvbc web [-addr 127.0.0.1:8080]\n\nTUI flags:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; use gvbc -h for help", flags.Arg(0))
	}
	return run(*debug, *debugLogFile, *fps)
}

func runWeb(args []string) error {
	flags := flag.NewFlagSet("gvbc web", flag.ContinueOnError)
	address := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; use gvbc web -h for help", flags.Arg(0))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return web.Serve(ctx, *address)
}

// run configures file logging and starts the calculator in the terminal's
// alternate screen. fps controls rendering, not the display's video refresh rate.
func run(debug bool, debugLogFile string, fps int) error {
	if debug {
		f, err := tea.LogToFile(debugLogFile, "debug")
		if err != nil {
			return err
		}
		defer f.Close()
		slog.SetDefault(slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelDebug})))
	} else {
		// Console logs would interfere with Bubble Tea's screen rendering.
		slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	}
	m := tui.NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithFPS(fps))
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/HP-jh/TarsVoiceCorrection/internal/corrector"
	"github.com/HP-jh/TarsVoiceCorrection/internal/mcp"
	"github.com/HP-jh/TarsVoiceCorrection/internal/version"
)

func main() {
	transport := flag.String("transport", "stdio", "MCP transport: stdio | sse | streamable")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address for sse/streamable transports")
	showVersion := flag.Bool("version", false, "print version and exit")
	checkUpdate := flag.Bool("check-update", false, "check GitHub Releases for a newer version")
	applyUpdate := flag.Bool("apply-update", false, "download and install the latest release")
	flag.Parse()

	if *showVersion {
		fmt.Printf("tars-voice-correction %s\n", version.Version)
		return
	}
	if *checkUpdate {
		runUpdateCheck(version.Version)
		return
	}
	if *applyUpdate {
		runUpdateApply(version.Version)
		return
	}

	corr, err := corrector.NewCorrector()
	if err != nil {
		fmt.Fprintf(os.Stderr, "init corrector: %v\n", err)
		os.Exit(1)
	}
	server := mcp.NewServer(corr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch *transport {
	case "stdio":
		server.SetTransport(mcp.NewStdioTransport(server))
	case "sse":
		server.SetTransport(mcp.NewSSETransport(server, *addr))
	case "streamable":
		server.SetTransport(mcp.NewStreamableTransport(server, *addr))
	default:
		fmt.Fprintf(os.Stderr, "unsupported transport %q (want stdio, sse or streamable)\n", *transport)
		os.Exit(2)
	}

	if err := server.Run(ctx); err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "server exited: %v\n", err)
		os.Exit(1)
	}
}

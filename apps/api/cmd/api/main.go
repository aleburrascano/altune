package main

import (
	"altune/api/app"
	"altune/api/cmd/api/commands"
	"altune/api/shared/config"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

const telemetryFlushTimeout = 5 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	setupLogging := logging.SetupTo
	if cfg.Environment().IsDevelopment() {
		setupLogging = logging.SetupDevelopmentTo
	}
	logRing := setupLogging(os.Stdout, cfg.LogLevel)

	if err := dispatch(cfg, logRing, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dispatch(cfg *config.Config, logRing *logging.RingBuffer, argv []string) error {
	if len(argv) == 0 {
		return runServer(cfg, logRing)
	}
	cmd, args := argv[0], argv[1:]
	switch cmd {
	case "serve":
		return runServer(cfg, logRing)
	case "health-check":
		return reportCommand(commands.RunHealthCheck(cfg, runMode(cmd, args, "fix")))
	case "check-config":
		return reportCommand(commands.RunCheckConfig(cfg, os.Stdout))
	case "journey-check":
		return reportCommand(commands.RunJourneyCheck(cfg))
	case "sweep-staging-audio":
		return reportCommand(commands.RunSweepStagingAudio(cfg, runMode(cmd, args, "execute")))
	case "create-staging-user":
		return reportCommand(commands.RunCreateStagingUser(cfg, stagingUserRequest(cmd, args), os.Stdout))
	case "search-catalog-load":
		return reportCommand(commands.RunSearchCatalogLoad(cfg, searchCatalogLoadRequest(cmd, args)))
	default:
		return fmt.Errorf("unknown command: %s\nUsage: api [serve|health-check|check-config|journey-check|sweep-staging-audio|create-staging-user|search-catalog-load]", cmd)
	}
}

func stagingUserRequest(name string, args []string) commands.StagingUserRequest {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	var req commands.StagingUserRequest
	fs.StringVar(&req.Email, "email", "", "email of the user to create")
	fs.StringVar(&req.OutPath, "out", "", "new file that receives the email and password, mode 600")
	fs.StringVar(&req.EmailVar, "email-var", "USER_EMAIL", "variable name for the email line")
	fs.StringVar(&req.PasswordVar, "password-var", "USER_PASSWORD", "variable name for the password line")
	_ = fs.Parse(args)
	return req
}

const defaultLoadTimeout = 8 * time.Hour

func searchCatalogLoadRequest(name string, args []string) commands.SearchCatalogLoadRequest {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	var req commands.SearchCatalogLoadRequest
	fs.DurationVar(&req.Timeout, "timeout", defaultLoadTimeout, "longest the load may run; it streams the latest full dump and its derived dump once and swaps the mirror only when both are read")
	_ = fs.Parse(args)
	return req
}

func reportCommand(err error) error {
	if err != nil {
		return fmt.Errorf("ERROR: %w", err)
	}
	return nil
}

func runServer(cfg *config.Config, logRing *logging.RingBuffer) error {
	shutdown, err := telemetry.Setup(context.Background(), telemetry.Service{Name: "altune-api", Version: app.BuildCommit(), Environment: cfg.Env}, os.Getenv)
	if err != nil {
		return fmt.Errorf("telemetry setup: %w", err)
	}
	a := app.New(app.Deps{Config: cfg, LogRing: logRing})
	runErr := a.Run(context.Background())
	flushCtx, cancel := context.WithTimeout(context.Background(), telemetryFlushTimeout)
	flushErr := shutdown(flushCtx)
	cancel()
	if flushErr != nil {
		fmt.Fprintf(os.Stderr, "telemetry flush: %v\n", flushErr)
	}
	if runErr != nil {
		return fmt.Errorf("server error: %w", runErr)
	}
	return nil
}

func runMode(name string, args []string, flagName string) commands.RunMode {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	apply := fs.Bool(flagName, false, "apply changes instead of a dry-run")
	_ = fs.Parse(args)
	if *apply {
		return commands.Apply
	}
	return commands.DryRun
}

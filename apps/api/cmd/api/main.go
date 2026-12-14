package main

import (
	"altune/api/app"
	"altune/api/cmd/api/commands"
	"altune/api/cmd/api/commands/matchertrain"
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

	logOut := os.Stdout
	if writesData(os.Args[1:]) {
		logOut = os.Stderr
	}
	setupLogging := logging.SetupTo
	if cfg.Environment().IsDevelopment() {
		setupLogging = logging.SetupDevelopmentTo
	}
	logRing := setupLogging(logOut, cfg.LogLevel)

	if err := dispatch(cfg, logRing, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writesData(argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	switch argv[0] {
	case "search-replay-capture", "search-replay-facts", "search-replay-score", "search-train-matcher", "discography-replay-capture", "discography-replay-score":
		return true
	}
	return false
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
	case "search-replay-capture":
		return reportCommand(commands.RunSearchReplayCapture(cfg, os.Stdin, os.Stdout, os.Stderr))
	case "search-replay-facts":
		return reportCommand(commands.RunSearchReplayFacts(cfg, os.Stdin, os.Stdout, os.Stderr))
	case "search-replay-score":
		return reportCommand(commands.RunSearchReplayScore(cfg, os.Stdin, os.Stdout, recordingsPath(cmd, args)))
	case "search-train-matcher":
		return reportCommand(commands.RunSearchTrainMatcher(trainRequest(cmd, args), os.Stdout))
	case "discography-replay-capture":
		return reportCommand(commands.RunDiscographyReplayCapture(cfg, os.Stdin, os.Stdout, os.Stderr))
	case "discography-replay-score":
		return reportCommand(commands.RunDiscographyReplayScore(os.Stdin, os.Stdout))
	default:
		return fmt.Errorf("unknown command: %s\nUsage: api [serve|health-check|check-config|journey-check|sweep-staging-audio|create-staging-user|search-replay-capture|search-replay-facts|search-replay-score|search-train-matcher|discography-replay-capture|discography-replay-score]", cmd)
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

func recordingsPath(name string, args []string) string {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	path := fs.String("recordings", "", "MusicBrainz recordings per ISRC (JSON lines of isrc and mbids), the truth the false merges are counted against")
	_ = fs.Parse(args)
	return *path
}

func trainRequest(name string, args []string) matchertrain.Request {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	req := matchertrain.Request{Options: matchertrain.DefaultOptions()}
	fs.StringVar(&req.SearchPath, "search", "", "search capture with facts (JSON lines)")
	fs.StringVar(&req.DiscographyPath, "discography", "", "discography capture with facts (JSON lines)")
	fs.StringVar(&req.OutPath, "out", "", "model file to write, only when a cutoff keeps the floors")
	fs.StringVar(&req.RecordingsPath, "recordings", "", "MusicBrainz recordings per ISRC (JSON lines of isrc and mbids), read as MusicBrainz facts")
	fs.IntVar(&req.Options.Floors.AtOne, "min-at-one", 0, "floor: taps found at #1")
	fs.IntVar(&req.Options.Floors.Found, "min-found", 0, "floor: taps found at all")
	fs.Float64Var(&req.Options.Floors.MRR, "min-mrr", 0, "floor: mean reciprocal rank")
	fs.BoolVar(&req.Options.UnconfirmedNegatives, "unconfirmed-negatives", false, "train on pairs with different ids that MusicBrainz facts do not confirm, as unlabeled negatives")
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

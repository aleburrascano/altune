package commands

import (
	"altune/api/app"
	"altune/api/auth"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	stagingDatabaseName = "altune_staging"
	credentialsFileMode = 0o600
	provisionPoolConns  = 2
)

var envVarName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

type StagingUserRequest struct {
	Email       string
	OutPath     string
	EmailVar    string
	PasswordVar string
}

type refuseEgress struct{}

func (refuseEgress) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("create-staging-user makes no outbound calls")
}

func RunCreateStagingUser(cfg *config.Config, req StagingUserRequest, out io.Writer) error {
	if err := requireStaging(cfg); err != nil {
		return err
	}
	if err := req.validate(); err != nil {
		return err
	}
	req.Email = strings.ToLower(req.Email)
	password, err := generatePassword(cfg.Auth.PasswordRequiredChars)
	if err != nil {
		return err
	}
	if err := writeCredentials(req, password); err != nil {
		return err
	}
	id, err := provisionUser(context.Background(), cfg, req.Email, password)
	if err != nil {
		return discardCredentials(req.OutPath, err)
	}
	if _, err := fmt.Fprintf(out, "created staging user %s; email and password written to %s (mode 600)\n", id, req.OutPath); err != nil {
		return fmt.Errorf("write result: %w", err)
	}
	return nil
}

func discardCredentials(path string, cause error) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("%w (and the credentials file %s could not be removed: %w)", cause, path, err)
	}
	return cause
}

func requireStaging(cfg *config.Config) error {
	if !cfg.Environment().IsStaging() {
		return fmt.Errorf("refusing: ENV is %q, create-staging-user runs only when ENV is staging", cfg.Env)
	}
	if !cfg.Auth.Enabled {
		return errors.New("refusing: AUTH_ENABLED is not set")
	}
	for name, raw := range map[string]string{"AUTH_DATABASE_URL": cfg.Auth.DatabaseURL, "DATABASE_URL": cfg.DatabaseURL} {
		if name == "DATABASE_URL" && raw == "" {
			continue
		}
		got, ok := databaseName(raw)
		if !ok {
			return fmt.Errorf("refusing: %s is not a database URL", name)
		}
		if got != stagingDatabaseName {
			return fmt.Errorf("refusing: %s names database %q, create-staging-user runs only on %q", name, got, stagingDatabaseName)
		}
	}
	return nil
}

func databaseName(raw string) (string, bool) {
	parsed, err := pgxpool.ParseConfig(raw)
	if err != nil || parsed.ConnConfig.Database == "" {
		return "", false
	}
	return parsed.ConnConfig.Database, true
}

func (r StagingUserRequest) validate() error {
	switch {
	case r.Email == "":
		return errors.New("--email is required")
	case r.OutPath == "":
		return errors.New("--out is required")
	case !envVarName.MatchString(r.EmailVar) || !envVarName.MatchString(r.PasswordVar) || r.EmailVar == r.PasswordVar:
		return errors.New("--email-var and --password-var must be two different names like SLO_PROOF_SENDER_EMAIL")
	}
	return nil
}

func writeCredentials(req StagingUserRequest, password string) error {
	file, err := os.OpenFile(req.OutPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, credentialsFileMode)
	if err != nil {
		return fmt.Errorf("create credentials file %s (it must not exist yet): %w", req.OutPath, err)
	}
	_, writeErr := fmt.Fprintf(file, "%s=%s\n%s=%s\n", req.EmailVar, req.Email, req.PasswordVar, password)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(req.OutPath)
		return fmt.Errorf("write credentials file %s: %w", req.OutPath, err)
	}
	return nil
}

func provisionUser(ctx context.Context, cfg *config.Config, email, password string) (string, error) {
	pool, err := database.NewPool(ctx, cfg.Auth.DatabaseURL, provisionPoolConns)
	if err != nil {
		return "", fmt.Errorf("auth database connection failed: %w", err)
	}
	defer pool.Close()
	provisioner, err := newProvisioner(cfg, pool)
	if err != nil {
		return "", err
	}
	id, err := provisioner.CreateUser(ctx, email, password)
	if err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func newProvisioner(cfg *config.Config, pool *pgxpool.Pool) (*auth.Provisioner, error) {
	provisioner, err := auth.NewProvisioner(auth.Deps{
		Pool: pool, Transport: refuseEgress{}, IDs: ids.Real, Now: clock.Now, Settings: app.AuthSettings(cfg),
	})
	if err != nil {
		return nil, fmt.Errorf("auth module: %w", err)
	}
	return provisioner, nil
}

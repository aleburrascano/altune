package commands

import (
	"altune/go-api/internal/shared/config"
	"fmt"
	"io"
)

func RunCheckConfig(cfg *config.Config, w io.Writer) error {
	if cfg.Environment().IsDevelopment() {
		return fmt.Errorf("ENV is %q, so the production-only rules (TLS on DATABASE_URL, for one) did not run; set ENV to the tier being checked", cfg.Env)
	}
	if _, err := fmt.Fprintf(w, "config ok: ENV=%s\n", cfg.Env); err != nil {
		return fmt.Errorf("write result: %w", err)
	}
	return nil
}

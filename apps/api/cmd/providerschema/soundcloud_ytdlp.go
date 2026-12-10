package main

import (
	"altune/api/shared/childprocess"
	"context"
	"fmt"
	"strings"
	"time"
)

const soundCloudYtdlpTimeout = 90 * time.Second

type ytdlpRunner func(ctx context.Context, args []string) ([]byte, error)

func execYtdlp(ctx context.Context, args []string) ([]byte, error) {
	out, stderr, err := childprocess.Run(ctx, "yt-dlp", args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr))
	}
	return []byte(out), nil
}

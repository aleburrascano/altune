package ytdlp

import (
	"altune/api/shared/childprocess"
	"context"
	"fmt"
	"strings"
)

const binaryName = "yt-dlp"

func DumpJSON(ctx context.Context, args []string) (lines [][]byte, stderr string, err error) {
	return DumpJSONFrom(ctx, binaryName, args)
}

func DumpJSONFrom(ctx context.Context, binary string, args []string) (lines [][]byte, stderr string, err error) {
	stdout, capturedStderr, stdoutTruncated, runErr := childprocess.RunCapture(ctx, binary, args...)
	if runErr != nil {
		return nil, capturedStderr, fmt.Errorf("run yt-dlp: %w", runErr)
	}
	if stdoutTruncated {
		return nil, capturedStderr, fmt.Errorf("read yt-dlp output: %w", childprocess.ErrOutputTruncated)
	}
	return nonEmptyLines(stdout), "", nil
}

func nonEmptyLines(stdout string) [][]byte {
	var lines [][]byte
	for _, line := range strings.Split(stdout, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, []byte(line))
		}
	}
	return lines
}

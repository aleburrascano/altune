package pipeline

import "altune/api/download/internal/core"

func sourceKey(rawURL string) string { return core.SourceKey(rawURL) }

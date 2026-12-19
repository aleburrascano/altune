package pipeline

import "altune/api/download/internal/domain"

func sourceKey(rawURL string) string { return domain.SourceKey(rawURL) }

package providers

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"errors"
	"fmt"
	"net/http"
)

func ArtworkFailure(source core.Provider, err error) (string, error) {
	var statusErr outbound.StatusError
	if errors.As(err, &statusErr) && (statusErr.UpstreamStatus() == http.StatusNotFound || statusErr.UpstreamStatus() == http.StatusBadRequest) {
		return "", nil
	}
	return "", fmt.Errorf("%w: %s: %w", core.ErrArtworkUnavailable, source, err)
}

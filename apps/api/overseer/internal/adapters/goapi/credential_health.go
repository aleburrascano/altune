package goapi

import (
	"errors"
	"fmt"
)

const unclassifiedRefreshFailure = "unclassified"

func refreshFailureClass(err error) string {
	if err == nil {
		return ""
	}
	var refreshErr *TokenRefreshError
	if !errors.As(err, &refreshErr) {
		return unclassifiedRefreshFailure
	}
	if refreshErr.Status == 0 {
		return refreshErr.Stage
	}
	if refreshErr.Stage == "status" {
		return fmt.Sprintf("status %d", refreshErr.Status)
	}
	return fmt.Sprintf("%s status %d", refreshErr.Stage, refreshErr.Status)
}

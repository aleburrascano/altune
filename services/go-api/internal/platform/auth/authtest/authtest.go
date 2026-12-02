package authtest

import (
	"altune/go-api/internal/platform/auth/internal/adapters/handler"
	authtelemetry "altune/go-api/internal/platform/auth/internal/adapters/telemetry"
	"altune/go-api/internal/platform/auth/internal/domain"
)

var ErrorCodes = handler.ErrorCodes

type MetricsSnapshot = authtelemetry.Snapshot

const ReasonSignatureInvalid = domain.ReasonSignatureInvalid

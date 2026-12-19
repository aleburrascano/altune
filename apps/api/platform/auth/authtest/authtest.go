package authtest

import (
	"altune/api/platform/auth/internal/adapters/handler"
	authtelemetry "altune/api/platform/auth/internal/adapters/telemetry"
	"altune/api/platform/auth/internal/core"
)

var ErrorCodes = handler.ErrorCodes

type MetricsSnapshot = authtelemetry.Snapshot

const ReasonSignatureInvalid = core.ReasonSignatureInvalid

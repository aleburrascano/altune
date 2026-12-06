package telemetry

import "altune/api/shared/telemetry/internal/adapters/otlp"

type (
	Service     = otlp.Service
	ClientEvent = otlp.ClientEvent
	ClientInfo  = otlp.ClientInfo
)

const (
	ScopeName        = otlp.ScopeName
	AppVersionHeader = otlp.AppVersionHeader
	PlatformHeader   = otlp.PlatformHeader
)

var (
	Setup           = otlp.Setup
	RequestSpan     = otlp.RequestSpan
	ClientOf        = otlp.ClientOf
	NewClientEvents = otlp.NewClientEvents
)

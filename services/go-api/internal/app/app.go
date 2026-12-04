package app

import "altune/go-api/internal/app/internal/wiring"

type (
	Deps        = wiring.Deps
	EvalHandles = wiring.EvalHandles
)

var (
	AudioStoreSettings   = wiring.AudioStoreSettings
	BuildCommit          = wiring.BuildCommit
	DownloadSettings     = wiring.DownloadSettings
	NewEvalDiscovery     = wiring.NewEvalDiscovery
	NewProviderTransport = wiring.NewProviderTransport
	NewTracker           = wiring.NewTracker
)

func New(d Deps) *wiring.Module {
	return wiring.New(d)
}

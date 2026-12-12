package app

import "altune/api/app/internal/wiring"

type (
	Deps        = wiring.Deps
	EvalHandles = wiring.EvalHandles
)

var (
	AudioStoreSettings   = wiring.AudioStoreSettings
	AuthSettings         = wiring.AuthSettings
	BuildCommit          = wiring.BuildCommit
	DownloadSettings     = wiring.DownloadSettings
	NewEvalDiscovery     = wiring.NewEvalDiscovery
	NewProviderTransport = wiring.NewProviderTransport
	NewTracker           = wiring.NewTracker
)

func New(d Deps) *wiring.Module {
	return wiring.New(d)
}

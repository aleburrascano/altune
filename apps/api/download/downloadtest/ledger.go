package downloadtest

import "altune/api/download/internal/adapters/memory"

type (
	Ledger      = memory.Ledger
	LedgerTrack = memory.LedgerTrack
)

var NewLedger = memory.NewLedger

type PipelineEvents = memory.PipelineEvents

var NewPipelineEvents = memory.NewPipelineEvents

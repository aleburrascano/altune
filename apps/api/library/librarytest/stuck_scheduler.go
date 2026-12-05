package librarytest

import (
	"altune/api/library/internal/adapters/memory"
)

type StuckScheduler = memory.StuckScheduler

var AssertScheduleDeadline = memory.AssertScheduleDeadline

package core

type ShutdownResult int

const (
	LockReleased ShutdownResult = iota
	LockKept
)

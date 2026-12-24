package core

import (
	"altune/api/shared/ids"
	"fmt"
)

type ClaimNumber int

const NoClaim ClaimNumber = -1

func (n ClaimNumber) CheckAgainst(current ClaimNumber) error {
	switch {
	case n == NoClaim:
		return nil
	case n <= 0:
		return ErrClaimNumberMissing
	case current > 0 && current != n:
		return fmt.Errorf("claim %d holds the job, the caller holds claim %d: %w", current, n, ErrLeaseLost)
	}
	return nil
}

func (n ClaimNumber) AttemptNumber() int { return max(int(n), 0) }

type Attempt struct {
	Number    int
	IsRunning bool
}

type TrackClaim struct {
	TrackID ids.TrackId
	UserID  ids.UserId
	Number  ClaimNumber
}

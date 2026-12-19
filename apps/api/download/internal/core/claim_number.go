package core

import "altune/api/shared/ids"

type ClaimNumber int

type TrackClaim struct {
	TrackID ids.TrackId
	UserID  ids.UserId
	Number  ClaimNumber
}

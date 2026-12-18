package domain

import "altune/api/shared/ids"

type RejectionBasis struct {
	ExpectedSeconds float64
	ReferenceMBID   MBID
}

type CandidateRejectionRecord struct {
	TrackID   ids.TrackId
	SourceKey string
	Reason    string
	Detail    string
	Basis     RejectionBasis
}

type PriorRejection struct {
	SourceKey string
	Basis     *RejectionBasis
}

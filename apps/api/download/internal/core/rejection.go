package core

import "altune/api/shared/ids"

type RejectionBasis struct {
	ExpectedSeconds float64
	ReferenceMBID   MBID
}

type CandidateRejectionRecord struct {
	TrackID   ids.TrackId
	SourceKey SourceKey
	Reason    string
	Detail    string
	Basis     RejectionBasis
}

type PriorRejection struct {
	SourceKey SourceKey
	Basis     *RejectionBasis
}

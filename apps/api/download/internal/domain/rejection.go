package domain

type RejectionBasis struct {
	ExpectedSeconds float64
	ReferenceMBID   MBID
}

type CandidateRejectionRecord struct {
	TrackID   TrackID
	SourceKey string
	Reason    string
	Detail    string
	Basis     RejectionBasis
}

type PriorRejection struct {
	SourceKey string
	Basis     *RejectionBasis
}

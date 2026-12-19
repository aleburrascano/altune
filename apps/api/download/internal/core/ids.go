package core

import "altune/api/shared/music"

type SourceKey string

type AudioRef string

type ISRC string

func (i ISRC) Canonical() string { return music.CanonicalISRC(string(i)) }

type SourceFormatID string

type MBID string

type ExternalID string

type FingerprintID string

type PipelineEventID string

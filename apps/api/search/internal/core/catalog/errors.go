package catalog

import "errors"

var (
	ErrMissingColumn = errors.New("a kept table's row lacks a kept column")
	ErrBadValue      = errors.New("a kept column holds a value of the wrong kind")
	ErrBadSequence   = errors.New("a MusicBrainz sequence number is a whole number above 0")
	ErrBadOp         = errors.New("a packet change is an insert, an update or a delete")
	ErrNotLoaded     = errors.New("the catalog mirror is not loaded from a dump yet")
	ErrSchemaChanged = errors.New("the packet's schema sequence is not the mirror's")
	ErrOutOfOrder    = errors.New("the packet does not follow the mirror's replication sequence")
	ErrPacketNotYet  = errors.New("MusicBrainz has not published the packet yet")
	ErrFeedRefused   = errors.New("MusicBrainz refused the replication token")
)

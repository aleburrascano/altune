package store

type GeniusPage string

func (p GeniusPage) Valid() bool { return false }

type WikidataID string

func (w WikidataID) Valid() bool { return false }

package service

const PanelUnavailable = "panel unavailable"

type UnavailableData struct{}

func (UnavailableData) IsBucketData() {}

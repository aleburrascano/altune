package core

type ProviderLink struct {
	Provider   Provider
	ExternalID ProviderExternalID
	URL        string
}

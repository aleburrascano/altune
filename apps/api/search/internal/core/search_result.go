package core

import "net/url"

type ProviderLink struct {
	Provider   Provider
	ExternalID ProviderExternalID
	URL        string
}

func SafeImageURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return ""
	}
	return raw
}

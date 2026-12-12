package config

import "strings"

type environment struct{ cfg *Config }

func (e environment) normalizedEnv() string {
	return strings.ToLower(strings.TrimSpace(e.cfg.Env))
}

var knownNonProductionEnvs = map[string]bool{
	"development": true,
	"test":        true,
	"staging":     true,
}

func (e environment) isKnownNonProductionEnv() bool {
	return knownNonProductionEnvs[e.normalizedEnv()]
}

func (e environment) IsDevelopment() bool {
	return e.normalizedEnv() == "development"
}

var nonProdHookEnvs = map[string]bool{
	"development": true,
	"test":        true,
}

func (e environment) IsStaging() bool {
	return e.normalizedEnv() == "staging"
}

func (e environment) TestAuthEnabled() bool {
	if !e.cfg.TestAuthOptIn || e.cfg.envDefaulted {
		return false
	}
	return nonProdHookEnvs[e.normalizedEnv()]
}

func (e environment) ProviderReplayEnabled() bool {
	if !e.cfg.ProviderReplayOptIn || e.cfg.ProviderReplayDir == "" {
		return false
	}
	return nonProdHookEnvs[e.normalizedEnv()]
}

func (e environment) AcquisitionFixtureEnabled() bool {
	if !e.cfg.AcquisitionFixtureOptIn && !e.ProviderReplayEnabled() {
		return false
	}
	return nonProdHookEnvs[e.normalizedEnv()]
}

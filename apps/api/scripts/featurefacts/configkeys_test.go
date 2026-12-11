package main

import (
	"slices"
	"strings"
	"testing"
)

func TestConfigKeys_ReadsEnvTagsAndNestedPrefixes(t *testing.T) {
	sources := writeTree(t, map[string]string{
		"shared/config/config.go": `package config

type Config struct {
	Host string ` + "`env:\"HOST\" envDefault:\"0.0.0.0\"`" + `
	Token string ` + "`env:\"TOKEN\"`" + `
	Auth authConfig ` + "`envPrefix:\"AUTH_\"`" + `
	hidden bool
}
`,
		"shared/config/auth.go": `package config

type authConfig struct {
	URL string ` + "`env:\"URL\"`" + `
	Self *authConfig ` + "`envPrefix:\"AGAIN_\"`" + `
}
`,
	})

	got, err := configKeys(sources)
	if err != nil {
		t.Fatalf("configKeys: %v", err)
	}
	want := []key{{Key: "AUTH_URL"}, {Key: "HOST", HasDefault: true}, {Key: "TOKEN"}}
	if !slices.Equal(got, want) {
		t.Errorf("keys = %v, want %v", got, want)
	}
}

func TestConfigKeys_NeverCarriesAValue(t *testing.T) {
	sources := writeTree(t, map[string]string{
		"shared/config/config.go": `package config

type Config struct {
	Key string ` + "`env:\"SECRET_KEY\" envDefault:\"hunter2\"`" + `
}
`,
	})

	got, err := configKeys(sources)

	if err != nil || strings.Contains(strings.Join([]string{got[0].Key}, ""), "hunter2") || !got[0].HasDefault {
		t.Errorf("keys = %v, err = %v, want the key and only the fact that a default exists", got, err)
	}
}

func TestConfigKeys_FailsWithoutAConfigStruct(t *testing.T) {
	sources := writeTree(t, map[string]string{"shared/config/config.go": "package config\n"})

	if _, err := configKeys(sources); err == nil {
		t.Error("configKeys without a Config struct succeeded, want an error")
	}
}

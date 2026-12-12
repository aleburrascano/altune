package ids

import (
	"strings"

	"github.com/google/uuid"
)

var derivedNamespace = uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://altune.app/derived-ids"))

func Derived(parts ...string) string {
	return uuid.NewSHA1(derivedNamespace, []byte(strings.Join(parts, "|"))).String()
}

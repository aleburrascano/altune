package shell

import (
	"altune/api/search/internal/core"
	"fmt"
)

type collaborator struct {
	name    string
	missing bool
}

func requireCollaborators(service string, collaborators ...collaborator) error {
	for _, c := range collaborators {
		if c.missing {
			return fmt.Errorf("%w: %s needs %s", core.ErrArtistPageCollaboratorRequired, service, c.name)
		}
	}
	return nil
}

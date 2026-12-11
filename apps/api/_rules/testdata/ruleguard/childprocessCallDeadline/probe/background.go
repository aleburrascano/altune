package probe

import (
	"altune/api/shared/childprocess"
	"context"
)

func Version() (string, error) {
	out, _, err := childprocess.Run(context.Background(), "git", "version")
	return out, err
}

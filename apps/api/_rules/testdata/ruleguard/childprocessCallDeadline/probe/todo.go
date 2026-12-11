package probe

import (
	"altune/api/shared/childprocess"
	"context"
)

func Status() (string, error) {
	out, _, err := childprocess.RunWithEnv(context.TODO(), nil, "git", "status")
	return out, err
}

package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"

	"github.com/jackc/pgx/v5"
)

type InPlaceVerdicts struct {
	FileChanged bool
	MirrorFails error
	Locked      []core.AudioRef
	Mirrored    []core.Grade
}

var _ ports.InPlaceVerdicts = (*InPlaceVerdicts)(nil)

func (v *InPlaceVerdicts) LockCheckedFile(_ ids.TrackId, audioRef core.AudioRef) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error {
		v.Locked = append(v.Locked, audioRef)
		if v.FileChanged {
			return database.ErrRowChanged
		}
		return nil
	})
}

func (v *InPlaceVerdicts) MirrorInPlaceVerdict(_ ids.TrackId, _ core.InPlaceRecord, grade core.Grade) database.Step {
	return database.StepOf(func(context.Context, pgx.Tx) error {
		v.Mirrored = append(v.Mirrored, grade)
		return v.MirrorFails
	})
}

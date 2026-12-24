package unreleased

import "altune/api/search/internal/core"

type Catalog struct {
	Name   string
	Titles []string
	Albums []string
}

type Released struct{}

func NewReleased(titles, albums []string) Released { return Released{} }

func (r Released) Title(title string) bool { return false }

func (r Released) Detail(d Detail) bool { return false }

func DropReleased(songs []Song, r Released) []Song { return nil }

func DetailWanted(songs []Song) []core.GeniusID { return nil }

func WithDetails(songs []Song, details map[core.GeniusID]Detail, r Released) []Song { return nil }

func Assemble(genius, sheets []Song, r Released) []Song { return nil }

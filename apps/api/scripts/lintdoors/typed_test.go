package main

import (
	"strings"
	"testing"
)

func typedTree(t *testing.T) string {
	t.Helper()
	dir := shapeTree(t)
	writeFile(t, dir, "library/library.go", "package library\n\nfunc New() {}\n")
	writeFile(t, dir, "library/README.md", "`library` owns the one thing it does for its callers.\n\n## Must not\n")
	writeFile(t, dir, "library/CLAUDE.md", "@README.md\n")
	writeFile(t, dir, "library/librarytest/librarytest.go", "package librarytest\n")
	writeFile(t, dir, "library/internal/core/errors.go", "package core\n")
	writeFile(t, dir, "library/internal/shell/use.go", "package shell\n")
	writeFile(t, dir, "library/internal/ports/ports.go", "package ports\n")
	writeFile(t, dir, "library/internal/contracttest/c.go", "package contracttest\n")
	writeFile(t, dir, "library/internal/adapters/handler/routes.go", "package handler\n\nimport _ \"github.com/go-chi/chi/v5\"\n")
	writeFile(t, dir, "library/internal/adapters/handler/errors.go", "package handler\n\nimport _ \"example/api/shared/apierror\"\n")
	writeFile(t, dir, "library/internal/adapters/handler/dto.go", "package handler\n\ntype trackID string\n\ntype trackDTO struct {\n\tID trackID `json:\"id\"`\n}\n")
	return dir
}

func TestTypedTreeIsClean(t *testing.T) {
	code, out := shape(t, typedTree(t))

	if code != 0 {
		t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
	}
}

func TestShapeRefusesAnUntypedValueInATypedModule(t *testing.T) {
	cases := map[string]struct {
		file string
		body string
		want string
	}{
		"any in a core struct": {
			"library/internal/core/t.go",
			"package core\n\ntype T struct{ Extra any }\n",
			"any carries no type",
		},
		"any in a slice of core": {
			"library/internal/core/track/t.go",
			"package track\n\nfunc F(args ...any) {}\n",
			"any carries no type",
		},
		"interface{} in a core function": {
			"library/internal/core/f.go",
			"package core\n\nfunc F(v interface{}) {}\n",
			"interface{} carries no type",
		},
		"map of any in a dto": {
			"library/internal/adapters/handler/dto.go",
			"package handler\n\ntype extras struct {\n\tFields map[string]any `json:\"fields\"`\n}\n",
			"any carries no type",
		},
		"a bare string id in a core struct": {
			"library/internal/core/t.go",
			"package core\n\ntype T struct{ TrackID string }\n",
			"field TrackID is an id held as a bare string",
		},
		"a bare int id in a dto": {
			"library/internal/adapters/handler/dto.go",
			"package handler\n\ntype q struct {\n\tDeezerID int64 `query:\"deezer_id\"`\n}\n",
			"field DeezerID is an id held as a bare int64",
		},
		"a pointer to a bare id": {
			"library/internal/core/t.go",
			"package core\n\ntype T struct{ catalogMBID *string }\n",
			"field catalogMBID is an id held as a bare string",
		},
		"a list of bare ids": {
			"library/internal/adapters/handler/dto.go",
			"package handler\n\ntype r struct {\n\tTrackIDs []string `json:\"track_ids\"`\n}\n",
			"field TrackIDs is an id held as a bare string",
		},
		"a bare field named id": {
			"library/internal/core/t.go",
			"package core\n\ntype T struct{ id string }\n",
			"field id is an id held as a bare string",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := typedTree(t)
			writeFile(t, dir, tc.file, tc.body)

			code, out := shape(t, dir)

			if code != 1 || !strings.Contains(out, tc.want) {
				t.Fatalf("exit = %d, want 1 with %q; output:\n%s", code, tc.want, out)
			}
			if !strings.Contains(out, `read apps/api/README.md, section "`+sectionTyped+`"`) {
				t.Fatalf("the message does not name the README section:\n%s", out)
			}
		})
	}
}

func TestShapeAcceptsTypedValuesInATypedModule(t *testing.T) {
	cases := map[string]struct {
		file string
		body string
	}{
		"a generic bound of any": {
			"library/internal/core/clone.go",
			"package core\n\nfunc clone[T any](p *T) *T { return p }\n\ntype box[T any] struct{ v T }\n",
		},
		"named id types": {
			"library/internal/core/ids.go",
			"package core\n\ntype MBID string\n\ntype DeezerID int64\n\ntype T struct {\n\tMBID     MBID\n\tDeezerID DeezerID\n\tTrackIDs []MBID\n}\n",
		},
		"a field that only ends in the letters id": {
			"library/internal/core/valid.go",
			"package core\n\ntype T struct {\n\tValid bool\n\tPaid  string\n}\n",
		},
		"a flag that is a bool and carries an id in its name": {
			"library/internal/core/flag.go",
			"package core\n\ntype T struct {\n\tHasStrongID bool\n\tIsTrackID   bool\n}\n",
		},
		"any in a test file": {
			"library/internal/core/t_test.go",
			"package core\n\nvar _ any\n",
		},
		"any outside core and dto.go": {
			"library/internal/shell/use.go",
			"package shell\n\nvar _ any\n",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := typedTree(t)
			writeFile(t, dir, tc.file, tc.body)

			code, out := shape(t, dir)

			if code != 0 {
				t.Fatalf("exit = %d, want 0; output:\n%s", code, out)
			}
		})
	}
}

func TestShapeRefusesAnUntypedValueInAnyModule(t *testing.T) {
	dir := shapeTree(t)
	writeFile(t, dir, "lib/internal/core/t.go", "package core\n\ntype T struct {\n\tTrackID string\n\tExtra   any\n}\n")

	code, out := shape(t, dir)

	if code != 1 {
		t.Fatalf("exit = %d, want 1; output:\n%s", code, out)
	}
	for _, want := range []string{"field TrackID is an id held as a bare string", "any carries no type"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not say %q:\n%s", want, out)
		}
	}
}

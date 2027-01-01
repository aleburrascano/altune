package main

import (
	"altune/api/shared/background"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const featRepo = "feat/internal/adapters/persistence/track_repo.go"

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func newTree(t *testing.T) string {
	t.Helper()
	return treeIn(t, t.TempDir())
}

func treeIn(t *testing.T, dir string) string {
	t.Helper()
	writeFile(t, dir+"/go.mod", "module example/api\n\ngo 1.26\n")
	writeFile(t, dir+"/migrations/001.sql", "CREATE TABLE IF NOT EXISTS tracks (id int);\nCREATE TABLE plays (id int);\nCREATE TABLE old_stuff (id int);\n")
	writeFile(t, dir+"/migrations/002.sql", "DROP TABLE IF EXISTS old_stuff;\n")
	writeFile(t, dir+"/feat/feat.go", "package feat\n")
	writeFile(t, dir+"/"+featRepo, "package persistence\n\nconst q = `INSERT INTO tracks (id) VALUES (1)`\n\nconst p = `INSERT INTO plays (id) VALUES (1)`\n")
	writeFile(t, dir+"/other/other.go", "package other\n")
	writeFile(t, dir+"/shared/clock/c.go", "package clock\n")
	writeFile(t, dir+"/plat/auth/auth.go", "package auth\n")
	return dir
}

func lint(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	var code int
	if err := background.Try("lintarch run", func() { code = run(args, &stdout, &stderr) }); err != nil {
		t.Fatalf("run %q: %v", args, err)
	}
	return code, stdout.String(), stderr.String()
}

func TestACleanTreeExitsZero(t *testing.T) {
	code, out, _ := lint(t, newTree(t))

	if code != 0 || out != "table ownership violations: 0\n" {
		t.Fatalf("exit = %d:\n%s", code, out)
	}
}

func TestOnlyTheOwnerWritesATable(t *testing.T) {
	cases := map[string]struct {
		file, body string
		want       string
	}{
		"another module updates":         {"other/s.go", "package other\n\nconst q = `UPDATE tracks SET x = 1`\n", "module feat owns"},
		"another module inserts":         {"other/s.go", "package other\n\nconst q = \"insert into tracks (id) values (1)\"\n", "module feat owns"},
		"another module deletes":         {"other/s.go", "package other\n\nconst q = \"DELETE FROM tracks WHERE id = 1\"\n", "module feat owns"},
		"another module merges":          {"other/s.go", "package other\n\nconst q = \"MERGE INTO tracks USING plays ON true WHEN MATCHED THEN DO NOTHING\"\n", "module feat owns"},
		"another module truncates":       {"other/s.go", "package other\n\nconst q = \"TRUNCATE tracks\"\n", "module feat owns"},
		"a schema-qualified write":       {"other/s.go", "package other\n\nconst q = `UPDATE public.tracks SET x = 1`\n", "module feat owns"},
		"another module truncates table": {"other/s.go", "package other\n\nconst q = \"TRUNCATE TABLE tracks\"\n", "module feat owns"},
		"a group member writes":          {"plat/auth/s.go", "package auth\n\nconst q = \"UPDATE tracks SET x = 1\"\n", "plat/auth writes table tracks, which module feat owns"},
		"a command writes":               {"cmd/tool/main.go", "package main\n\nconst q = \"DELETE FROM tracks\"\n", "module feat owns"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/"+tc.file, tc.body)

			code, out, _ := lint(t, dir)

			if code != 1 || !strings.Contains(out, tc.want) {
				t.Fatalf("exit = %d, want 1 naming %q:\n%s", code, tc.want, out)
			}
		})
	}
}

func TestATableTwoModulesRepoFilesWriteIsFlaggedOnce(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/other/internal/adapters/persistence/plays_repo.go", "package persistence\n\nconst q = \"INSERT INTO tracks (id) VALUES (1)\"\n")

	code, out, _ := lint(t, dir)

	if n := strings.Count(out, "table tracks is written by the repo files of 2 modules (feat, other)"); code != 1 || n != 1 {
		t.Fatalf("exit = %d, the two-owner line %d times, want 1 and once:\n%s", code, n, out)
	}
}

func TestTheOwnerMayWriteItsTableOutsideItsRepoFile(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/feat/s.go", "package feat\n\nconst q = `UPDATE tracks SET x = 1`\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d, want 0 for the owner's own write:\n%s", code, out)
	}
}

func TestReadsProseCommentsAndTestFilesAreNotWrites(t *testing.T) {
	cases := map[string]struct {
		file, body string
	}{
		"another module reads":       {"other/s.go", "package other\n\nconst q = \"SELECT * FROM tracks WHERE id = 1\"\n"},
		"prose that names a table":   {"other/s.go", "package other\n\nconst p = \"update the queue when tracks change\"\n"},
		"a write in a Go comment":    {"other/c.go", "package other\n\n// UPDATE tracks SET x = 1\nconst z = 1\n"},
		"a write in a test file":     {"other/s_test.go", "package other_test\n\nconst q = \"INSERT INTO tracks (id) VALUES (1)\"\n"},
		"a write to a dropped table": {"other/d.go", "package other\n\nconst z = \"DELETE FROM old_stuff\"\n"},
		"a locking read in a repo":   {"other/internal/adapters/persistence/read_repo.go", "package persistence\n\nconst q = \"SELECT id FROM tracks FOR UPDATE\"\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/"+tc.file, tc.body)

			code, out, _ := lint(t, dir)

			if code != 0 {
				t.Fatalf("exit = %d:\n%s", code, out)
			}
		})
	}
}

const twoWrites = "package persistence\n\nconst first = `INSERT INTO tracks (id) VALUES (1)`\n\nconst second = \"UPDATE tracks SET x = 1\"\n\nconst third = `INSERT INTO plays (id) VALUES (1)`\n\n"

func TestTwoWritesInOneRepoFunctionNeedOneTransaction(t *testing.T) {
	cases := map[string]string{
		"two literals":                  twoWrites + "func Save(pool pool) {\n\tpool.Exec(`INSERT INTO tracks (id) VALUES (1)`)\n\tpool.Exec(\"DELETE FROM tracks WHERE id = 2\")\n}\n",
		"two named consts":              twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\tpool.Exec(second)\n}\n",
		"two statements in one literal": twoWrites + "func Save(pool pool) {\n\tpool.Exec(\"INSERT INTO tracks (id) VALUES (1); UPDATE tracks SET x = 1\")\n}\n",
		"a write left outside InTx":     twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\tdatabase.InTx(pool, func(tx pgx.Tx) error { return tx.Exec(second) })\n\tpool.Exec(second)\n}\n",
		"a const joined from literals":  twoWrites + "const joined = \"INSERT INTO \" + \"plays (id) VALUES (1)\"\n\nfunc Save(pool pool) {\n\tpool.Exec(first)\n\tpool.Exec(joined)\n}\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/"+featRepo, body)

			code, out, _ := lint(t, dir)

			if code != 1 || !strings.Contains(out, "transaction: Save runs 2 write statements outside one transaction") {
				t.Fatalf("exit = %d, want 1 naming Save:\n%s", code, out)
			}
		})
	}
}

func TestWritesThatShareATransactionAreNotFlagged(t *testing.T) {
	cases := map[string]string{
		"inside InTx":                twoWrites + "func Save(pool pool) {\n\tdatabase.InTx(pool, func(tx pgx.Tx) error {\n\t\ttx.Exec(first)\n\t\treturn tx.Exec(second)\n\t})\n}\n",
		"a pgx.Tx parameter":         twoWrites + "func Save(tx pgx.Tx) {\n\ttx.Exec(first)\n\ttx.Exec(second)\n}\n",
		"a sql.Tx parameter":         twoWrites + "func Save(tx *sql.Tx) {\n\ttx.Exec(first)\n\ttx.Exec(second)\n}\n",
		"a closure taking a tx":      twoWrites + "func Save(pool pool) {\n\tlock(func(tx pgx.Tx) error {\n\t\ttx.Exec(first)\n\t\treturn tx.Exec(second)\n\t})\n}\n",
		"one statement with a CTE":   twoWrites + "func Save(pool pool) {\n\tpool.Exec(\"WITH gone AS (DELETE FROM tracks WHERE id = 2) INSERT INTO tracks (id) VALUES (1)\")\n}\n",
		"one write per function":     twoWrites + "func Add(pool pool) {\n\tpool.Exec(first)\n}\n\nfunc Change(pool pool) {\n\tpool.Exec(second)\n}\n",
		"one write and a read":       twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\tpool.Query(\"SELECT id FROM tracks\")\n}\n",
		"a field named like a const": twoWrites + "func Save(pool pool, cfg config) {\n\tpool.Exec(first)\n\tcfg.second = 1\n\t_ = config{second: 2}\n}\n",
		"a local shadowing a const":  twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\tsecond := 3\n\tuse(second)\n}\n",
		"a parameter named second":   twoWrites + "func Save(pool pool, second int) {\n\tpool.Exec(first)\n\tuse(second)\n}\n",
		"a closure parameter named":  twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\teach(func(second int) { use(second) })\n}\n",
		"a var shadowing a const":    twoWrites + "func Save(pool pool) {\n\tpool.Exec(first)\n\tvar second = 3\n\tuse(second)\n}\n",
		"a range variable shadowing": twoWrites + "func Save(pool pool, xs []int) {\n\tpool.Exec(first)\n\tfor _, second := range xs {\n\t\tuse(second)\n\t}\n}\n",
		"one const in two branches":  twoWrites + "func Save(pool pool, again bool) {\n\tif again {\n\t\tpool.Exec(first)\n\t} else {\n\t\tpool.Exec(first)\n\t}\n}\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/"+featRepo, body)

			code, out, _ := lint(t, dir)

			if code != 0 {
				t.Fatalf("exit = %d:\n%s", code, out)
			}
		})
	}
}

func TestConstsInAnotherFileOfTheRepoPackageCount(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/feat/internal/adapters/persistence/queries.go", "package persistence\n\nconst addTrack = `INSERT INTO tracks (id) VALUES (1)`\n\nconst addPlay = \"INSERT INTO plays (id) VALUES (1)\"\n")
	writeFile(t, dir+"/"+featRepo, "package persistence\n\nfunc Save(pool pool) {\n\tpool.Exec(addTrack)\n\tpool.Exec(addPlay)\n}\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "transaction: Save runs 2 write statements outside one transaction") {
		t.Fatalf("exit = %d, want 1 naming Save:\n%s", code, out)
	}
}

func TestACreatedTableNoRepoFileWritesIsFlagged(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "\nCREATE TABLE orphans (id int);\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "migrations/004.sql:2: table: a migration creates table orphans") {
		t.Fatalf("exit = %d, want 1 naming orphans at its migration line:\n%s", code, out)
	}
}

func TestAWriteToATableNoRepoFileWritesIsFlagged(t *testing.T) {
	cases := map[string]string{
		"a module root file":                    "feat/s.go",
		"a persistence file not named _repo.go": "feat/internal/adapters/persistence/database.go",
	}
	for name, file := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE orphans (id int);\n")
			writeFile(t, dir+"/"+file, "package feat\n\nconst q = \"INSERT INTO orphans (id) VALUES (1)\"\n")

			code, out, _ := lint(t, dir)

			want := file + ":3: table: feat writes table orphans, but no module has an adapters/persistence/*_repo.go that writes it"
			if code != 1 || !strings.Contains(out, want) {
				t.Fatalf("exit = %d, want 1 naming the write:\n%s", code, out)
			}
		})
	}
}

func TestARenamedTableNoRepoWritesIsFlaggedWhereItWasCreated(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "\nCREATE TABLE orphans (id int);\n")
	writeFile(t, dir+"/migrations/005.sql", "ALTER TABLE orphans RENAME TO strays;\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "migrations/004.sql:2: table: a migration creates table strays") {
		t.Fatalf("exit = %d, want 1 naming strays at its CREATE line:\n%s", code, out)
	}
}

func TestViolationsAreOrderedByFileThenLine(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE zeta (id int);\nCREATE TABLE beta (id int);\n")
	writeFile(t, dir+"/migrations/005.sql", "CREATE TABLE alpha (id int);\n")

	_, out, _ := lint(t, dir)

	var places []string
	for line := range strings.Lines(out) {
		if place, _, found := strings.Cut(line, ": table:"); found {
			places = append(places, strings.TrimPrefix(place, dir+"/"))
		}
	}
	if got := strings.Join(places, " "); got != "migrations/004.sql:1 migrations/004.sql:2 migrations/005.sql:1" {
		t.Fatalf("violation order = %s:\n%s", got, out)
	}
}

func TestACreatedTableRenamedAndWrittenIsNotFlagged(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE orphans (id int);\nALTER TABLE orphans RENAME TO kept;\n")
	writeFile(t, dir+"/feat/internal/adapters/persistence/kept_repo.go", "package persistence\n\nconst q = \"INSERT INTO kept (id) VALUES (1)\"\n")

	code, out, _ := lint(t, dir)

	if code != 0 {
		t.Fatalf("exit = %d:\n%s", code, out)
	}
}

const retiringPath = "scripts/lintarch/retiring.txt"

func TestARetiringTableNoRepoWritesIsNotFlagged(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE search_models (id int);\n")
	writeFile(t, dir+"/"+retiringPath, "search_models #4481\n")

	code, out, _ := lint(t, dir)

	if code != 0 || out != "table ownership violations: 0\n" {
		t.Fatalf("exit = %d, want 0 for a listed table with no writer:\n%s", code, out)
	}
}

func TestARetiringTableAMigrationDroppedIsFlagged(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/"+retiringPath, "old_stuff #4481\n")

	code, out, _ := lint(t, dir)

	want := "scripts/lintarch/retiring.txt:1: retiring: old_stuff is listed as kept for a rollback, but no migration leaves it; remove the line"
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("exit = %d, want 1 naming the dropped table:\n%s", code, out)
	}
}

func TestARetiringTableARepoWritesIsFlagged(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/"+retiringPath, "# kept for a rollback\n\nplays #4481\n")

	code, out, _ := lint(t, dir)

	want := "scripts/lintarch/retiring.txt:3: retiring: plays is listed as kept for a rollback, but feat writes it; remove the line"
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("exit = %d, want 1 naming the written table and its writer:\n%s", code, out)
	}
}

func TestARetiringLineWithoutItsTicketIsFlagged(t *testing.T) {
	cases := map[string]string{
		"no ticket":          "search_models\n",
		"a ticket with no #": "search_models 4481\n",
		"a third word":       "search_models #4481 later\n",
		"a bare #":           "search_models #\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE search_models (id int);\n")
			writeFile(t, dir+"/"+retiringPath, body)

			code, out, _ := lint(t, dir)

			want := "scripts/lintarch/retiring.txt:1: retiring: a line is a table and the ticket that stops its writes, such as `search_models #4481`"
			if code != 1 || !strings.Contains(out, want) {
				t.Fatalf("exit = %d, want 1 naming the line:\n%s", code, out)
			}
		})
	}
}

func TestOwnedListsTheTablesAModuleOwns(t *testing.T) {
	cases := map[string]struct {
		module, otherRepo, want string
	}{
		"a module with repo files":  {"feat", "", "plays\ntracks\n"},
		"a module with none":        {"other", "", ""},
		"a table two modules write": {"feat", "INSERT INTO tracks (id) VALUES (1)", "plays\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			if tc.otherRepo != "" {
				writeFile(t, dir+"/other/internal/adapters/persistence/plays_repo.go", "package persistence\n\nconst q = \""+tc.otherRepo+"\"\n")
			}

			code, out, _ := lint(t, "--owned", tc.module, dir)

			if code != 0 || out != tc.want {
				t.Fatalf("exit = %d, owned tables %q, want %q", code, out, tc.want)
			}
		})
	}
}

func TestEveryTableDownloadOwnsIsNamedAsItsOwn(t *testing.T) {
	code, owned, stderr := lint(t, "--owned", "download", "../..")
	if code != 0 || owned == "" {
		t.Fatalf("--owned download = exit %d, %q, %q, want its tables", code, owned, stderr)
	}
	for table := range strings.Lines(owned) {
		if !strings.HasPrefix(table, "download_") {
			t.Errorf("download owns %q without the download_ prefix: download/internal/adapters/persistence/database.go would report its broken rule as the library's", strings.TrimSpace(table))
		}
	}
}

func TestTablesListsEveryTableWithItsOwner(t *testing.T) {
	code, out, _ := lint(t, "--tables", newTree(t))

	if code != 0 || out != "plays feat\ntracks feat\n" {
		t.Fatalf("exit = %d, tables:\n%q", code, out)
	}
}

func TestTablesNamesNoOwnerWhenNoneOrSeveralWrite(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE kept (id int);\n")
	writeFile(t, dir+"/other/internal/adapters/persistence/plays_repo.go", "package persistence\n\nconst q = \"INSERT INTO tracks (id) VALUES (1)\"\n")

	code, out, _ := lint(t, "--tables", dir)

	if code != 0 || out != "kept \nplays feat\ntracks \n" {
		t.Fatalf("exit = %d, tables:\n%q", code, out)
	}
}

func TestACreatedTableAfterAMultiLineCommentIsFlaggedAtItsOwnLine(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "/* kept\nfor notes */\nCREATE TABLE orphans (id int);\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "migrations/004.sql:3: table: a migration creates table orphans") {
		t.Fatalf("exit = %d, want 1 naming orphans at line 3:\n%s", code, out)
	}
}

func TestMigrationsLeaveTheTablesPostgresWouldHave(t *testing.T) {
	cases := map[string]struct {
		migration, want string
	}{
		"a DROP of two tables":        {"DROP TABLE IF EXISTS tracks, public.plays;\n", ""},
		"a CREATE in a line comment":  {"-- CREATE TABLE ghosts (id int);\n", "plays feat\ntracks feat\n"},
		"a CREATE in a block comment": {"/* old:\nCREATE TABLE ghosts (id int);\n*/\n", "plays feat\ntracks feat\n"},
		"an unlogged table":           {"CREATE UNLOGGED TABLE scratch (id int);\n", "plays feat\nscratch \ntracks feat\n"},
		"a temporary table":           {"CREATE TEMP TABLE scratch (id int);\n", "plays feat\ntracks feat\n"},
		"an unquoted upper-case name": {"CREATE TABLE Scratch (id int);\n", "plays feat\nscratch \ntracks feat\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/migrations/004.sql", tc.migration)

			code, out, _ := lint(t, "--tables", dir)

			if code != 0 || out != tc.want {
				t.Fatalf("exit = %d, tables %q, want %q", code, out, tc.want)
			}
		})
	}
}

type replay struct {
	statements []string
	tables     map[string]bool
}

func (r replay) then(statement, add, remove string) replay {
	tables := map[string]bool{}
	for name := range r.tables {
		tables[name] = true
	}
	delete(tables, remove)
	if add != "" {
		tables[add] = true
	}
	return replay{statements: append(slices.Clone(r.statements), statement), tables: tables}
}

func replays(r replay, depth int) []replay {
	all := []replay{r}
	if depth == 0 {
		return all
	}
	names := []string{"ka", "kb", "kc"}
	for _, a := range names {
		if !r.tables[a] {
			all = append(all, replays(r.then("CREATE TABLE "+a+" (id int);", a, ""), depth-1)...)
			continue
		}
		all = append(all, replays(r.then("DROP TABLE "+a+";", "", a), depth-1)...)
		for _, b := range names {
			if !r.tables[b] {
				all = append(all, replays(r.then("ALTER TABLE "+a+" RENAME TO "+b+";", b, a), depth-1)...)
			}
		}
	}
	return all
}

func TestTheTablesAreWhatEveryCreateDropAndRenameLeaveInOrder(t *testing.T) {
	for _, r := range replays(replay{tables: map[string]bool{}}, 4) {
		dir := newTree(t)
		writeFile(t, dir+"/migrations/004.sql", strings.Join(r.statements, "\n")+"\n")

		code, out, _ := lint(t, "--tables", dir)

		lines := []string{"plays feat\n", "tracks feat\n"}
		for name := range r.tables {
			lines = append(lines, name+" \n")
		}
		slices.Sort(lines)
		if want := strings.Join(lines, ""); code != 0 || out != want {
			t.Errorf("after %q: exit = %d, tables %q, want %q", r.statements, code, out, want)
		}
	}
}

func renamedTree(t *testing.T) string {
	t.Helper()
	dir := newTree(t)
	writeFile(t, dir+"/migrations/003.sql", "ALTER TABLE IF EXISTS public.plays RENAME TO scores;\nALTER TABLE scores RENAME COLUMN id TO score_id;\n")
	writeFile(t, dir+"/feat/internal/adapters/persistence/score_repo.go", "package persistence\n\nconst q = \"INSERT INTO scores (score_id) VALUES (1)\"\n")
	return dir
}

func TestARenamedTableKeepsItsOwner(t *testing.T) {
	dir := renamedTree(t)

	code, out, _ := lint(t, "--owned", "feat", dir)

	if code != 0 || out != "scores\ntracks\n" {
		t.Fatalf("exit = %d, owned tables after the rename %q", code, out)
	}
}

func TestAWriteToARenamedTableIsChecked(t *testing.T) {
	dir := renamedTree(t)
	writeFile(t, dir+"/other/s.go", "package other\n\nconst q = `UPDATE scores SET score_id = 2`\n")

	code, out, _ := lint(t, dir)

	if code != 1 || !strings.Contains(out, "other writes table scores, which module feat owns") {
		t.Fatalf("exit = %d, want 1 naming the renamed table:\n%s", code, out)
	}
}

func TestSummaryCountsTheViolationsOfEachFolder(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE orphans (id int);\n")
	writeFile(t, dir+"/other/s.go", "package other\n\nconst q = `UPDATE tracks SET x = 1`\n")
	writeFile(t, dir+"/other/s2.go", "package other\n\nconst q = `DELETE FROM tracks`\n")

	code, out, _ := lint(t, "--summary", dir)

	if want := "     1  migrations\n     2  other\ntable ownership violations: 3\n"; code != 1 || out != want {
		t.Fatalf("exit = %d, summary %q, want %q", code, out, want)
	}
}

func TestBadArgumentsExitTwoWithTheUsage(t *testing.T) {
	cases := map[string]func(dir string) []string{
		"an unknown flag":            func(dir string) []string { return []string{"--nope", dir} },
		"--owned without a module":   func(string) []string { return []string{"--owned"} },
		"--owned followed by a flag": func(dir string) []string { return []string{"--owned", "--tables", dir} },
		"two folders":                func(dir string) []string { return []string{dir, dir} },
		"--tables with --owned":      func(dir string) []string { return []string{"--tables", "--owned", "feat", dir} },
		"--summary with --tables":    func(dir string) []string { return []string{"--summary", "--tables", dir} },
		"--owned named twice":        func(dir string) []string { return []string{"--owned", "feat", "--owned", "other", dir} },
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)

			code, out, stderr := lint(t, args(dir)...)

			if code != 2 || !strings.HasPrefix(stderr, "usage: ") {
				t.Fatalf("exit = %d, want 2 with the usage, stderr %q:\n%s", code, stderr, out)
			}
		})
	}
}

func TestAMissingFolderExitsTwo(t *testing.T) {
	code, _, stderr := lint(t, filepath.Join(t.TempDir(), "missing"))

	if code != 2 || !strings.Contains(stderr, "lintarch:") {
		t.Fatalf("no such folder: exit = %d, stderr %q", code, stderr)
	}
}

func TestAFolderWithNoMigrationsExitsTwo(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/feat/feat.go", "package feat\n")

	code, out, stderr := lint(t, dir)

	if code != 2 || !strings.Contains(stderr, "lintarch: no migration in "+filepath.Join(dir, "migrations")) {
		t.Fatalf("exit = %d, stderr %q:\n%s", code, stderr, out)
	}
}

func TestARootFolderNamedLikeASkippedFolderOrAPatternIsStillRead(t *testing.T) {
	for _, name := range []string{"testdata", "w[1]"} {
		t.Run(name, func(t *testing.T) {
			dir := treeIn(t, filepath.Join(t.TempDir(), name))
			writeFile(t, dir+"/other/s.go", "package other\n\nconst q = `UPDATE tracks SET x = 1`\n")

			code, out, stderr := lint(t, dir)

			if code != 1 || !strings.Contains(out, "other writes table tracks, which module feat owns") {
				t.Fatalf("exit = %d, want 1 naming the write, stderr %q:\n%s", code, stderr, out)
			}
		})
	}
}

func TestEveryPlaceIsPrintedUnderTheFolderGiven(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/migrations/004.sql", "CREATE TABLE orphans (id int);\n")
	writeFile(t, dir+"/"+retiringPath, "old_stuff #4481\n")
	writeFile(t, dir+"/other/s.go", "package other\n\nconst q = `UPDATE tracks SET x = 1`\n")

	_, out, _ := lint(t, dir)

	for _, place := range []string{"migrations/004.sql:1: table:", retiringPath + ":1: retiring:", "other/s.go:3: table:"} {
		if !strings.Contains(out, filepath.Join(dir, place)) {
			t.Errorf("no %s under %s:\n%s", place, dir, out)
		}
	}
}

func TestAFolderItCannotListExitsTwoNamingIt(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a folder whatever its mode")
	}
	cases := map[string]struct {
		folder, step string
	}{
		"a top folder":                 {"locked", "read dir"},
		"a folder below a module root": {"feat/internal/core", "walk dir: open"},
		"the migrations folder":        {"migrations", "read dir"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			locked := filepath.Join(dir, tc.folder)
			writeFile(t, locked+"/x.go", "package x\n")
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(locked, 0o750) })

			code, _, stderr := lint(t, dir)

			if want := "lintarch: " + tc.step + " " + locked + ":"; code != 2 || !strings.HasPrefix(stderr, want) {
				t.Fatalf("exit = %d, want 2 and %q, stderr %q", code, want, stderr)
			}
		})
	}
}

func TestAGoFileOutsideTheModulesAndCmdIsNotRead(t *testing.T) {
	dir := newTree(t)
	writeFile(t, dir+"/scripts/tool/broken.go", "package main\n\nfunc {\n")

	code, out, stderr := lint(t, dir)

	if code != 0 || out != "table ownership violations: 0\n" {
		t.Fatalf("exit = %d, stderr %q:\n%s", code, stderr, out)
	}
}

func TestATreeItCannotReadExitsTwo(t *testing.T) {
	cases := map[string]struct {
		file, body string
		want       string
	}{
		"a Go file that does not parse":  {"feat/broken.go", "package feat\n\nfunc {\n", "lintarch: walk dir: parse"},
		"a retiring list it cannot read": {retiringPath + "/inside", "", "lintarch: read scripts/lintarch/retiring.txt"},
		"a migration it cannot read":     {"migrations/005.sql/inside", "", "migrations/005.sql: is a directory"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newTree(t)
			writeFile(t, dir+"/"+tc.file, tc.body)

			code, out, stderr := lint(t, dir)

			if code != 2 || !strings.Contains(stderr, tc.want) {
				t.Fatalf("exit = %d, want 2 with %q on stderr, got %q:\n%s", code, tc.want, stderr, out)
			}
		})
	}
}

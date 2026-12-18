package dbtest_test

import (
	"altune/api/shared/dbtest"
	"reflect"
	"testing"
)

func TestSplitStatements_SplitsANoTransactionMigrationLikePsqlDoes(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		want []string
	}{
		{"plain statements", "SET a = 1;\nSELECT 2;\n", []string{"SET a = 1", "SELECT 2"}},
		{"a last statement with no semicolon", "SELECT 1;\nSELECT 2", []string{"SELECT 1", "SELECT 2"}},
		{"comment-only parts are dropped", "-- migrate:no-transaction\nSELECT 1;\n-- trailing\n", []string{"-- migrate:no-transaction\nSELECT 1"}},
		{"a semicolon in a line comment", "SELECT 1 -- a; b\n;", []string{"SELECT 1 -- a; b"}},
		{"a semicolon in a block comment", "SELECT /* a; b */ 1;", []string{"SELECT /* a; b */ 1"}},
		{"a semicolon in a string, with a doubled quote", "SELECT 'it''s; fine';SELECT 2;", []string{"SELECT 'it''s; fine'", "SELECT 2"}},
		{"a dollar-quoted body", "CREATE PROCEDURE p() LANGUAGE plpgsql AS $$ BEGIN COMMIT; END $$;\nCALL p();", []string{"CREATE PROCEDURE p() LANGUAGE plpgsql AS $$ BEGIN COMMIT; END $$", "CALL p()"}},
		{"a tagged dollar-quoted body", "SELECT $body$ a; $$ b; $body$;SELECT 2;", []string{"SELECT $body$ a; $$ b; $body$", "SELECT 2"}},
		{"a positional parameter is not a quote", "SELECT $1; SELECT 2;", []string{"SELECT $1", "SELECT 2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := dbtest.SplitStatements(c.sql); !reflect.DeepEqual(got, c.want) {
				t.Errorf("SplitStatements(%q) = %q, want %q", c.sql, got, c.want)
			}
		})
	}
}

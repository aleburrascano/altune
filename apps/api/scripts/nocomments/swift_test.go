package main

import (
	"strings"
	"testing"
)

func TestSwiftMatchByExtension(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"apps/ios/AltuneKit/Package.swift", true},
		{"a.swift", true},
		{"a.SWIFT", false},
		{"a.swiftmodule", false},
		{"a.js", false},
	}
	for _, tc := range cases {
		if got := swiftKind.match(tc.path, nil); got != tc.want {
			t.Errorf("swiftKind.match(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func stripSwift(t *testing.T, src string) (string, int) {
	t.Helper()
	out, n, err := strip([]byte(src), swiftKind)
	if err != nil {
		t.Fatalf("strip %q: %v", src, err)
	}
	return string(out), n
}

func TestSwiftStripTable(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		want  string
		count int
	}{
		{"line comment on its own line", "let a = 1\n// note\nlet b = 2\n", "let a = 1\nlet b = 2\n", 1},
		{"doc comment", "/// Docs.\nfunc f() {}\n", "func f() {}\n", 1},
		{"trailing comment", "let a = 1 // why\nlet b = 2\n", "let a = 1\nlet b = 2\n", 1},
		{"mark and swiftlint directives are comments", "// MARK: - Foo\n// swiftlint:disable force_unwrapping\nlet a = 1\n", "let a = 1\n", 2},
		{"block comment", "/* a\n b */\nlet a = 1\n", "let a = 1\n", 1},
		{"nested block comment", "/* a /* b */ still comment */\nlet a = 1\n", "let a = 1\n", 1},
		{"deeply nested block comment", "/* 1 /* 2 /* 3 */ 2 */ 1 */ let a = 1\n", "let a = 1\n", 1},
		{"block comment inside a line", "let a = /* c */ 1\n", "let a = 1\n", 1},
		{"block comment holding line comment markers", "/* // not a line */\nlet a = 1\n", "let a = 1\n", 1},
		{"line comment holding block markers", "// /* open\nlet a = 1\n", "let a = 1\n", 1},
		{"double slash in a string", "let u = \"http://x\" // c\n", "let u = \"http://x\"\n", 1},
		{"block opener in a string", "let u = \"/* x\" // c\nlet v = 1\n", "let u = \"/* x\"\nlet v = 1\n", 1},
		{"escaped quote keeps the string open", "let u = \"a\\\"//b\" // c\n", "let u = \"a\\\"//b\"\n", 1},
		{"escaped backslash closes the string", "let u = \"a\\\\\" // c\n", "let u = \"a\\\\\"\n", 1},
		{"empty string", "let u = \"\" // c\n", "let u = \"\"\n", 1},
		{"multiline string keeps comment lookalikes", "let u = \"\"\"\n  // not\n  /* not\n  \"\"\" // c\n", "let u = \"\"\"\n  // not\n  /* not\n  \"\"\"\n", 1},
		{"multiline string holding quotes", "let u = \"\"\"\n  say \"hi\" and \"\"\n  // not\n  \"\"\"\n// c\n", "let u = \"\"\"\n  say \"hi\" and \"\"\n  // not\n  \"\"\"\n", 1},
		{"raw string one hash", "let u = #\"a // \"b\" \\n /* \"# // c\n", "let u = #\"a // \"b\" \\n /* \"#\n", 1},
		{"raw string backslash quote closes", "let u = #\"a\\\"# // c\n", "let u = #\"a\\\"#\n", 1},
		{"raw string two hashes", "let u = ##\"a\"# // \"##\n// c\n", "let u = ##\"a\"# // \"##\n", 1},
		{"raw string three hashes", "let u = ###\"a\"## // \"###\n", "let u = ###\"a\"## // \"###\n", 0},
		{"raw multiline string", "let u = #\"\"\"\n  // not\n  \"\"\"#\n// c\n", "let u = #\"\"\"\n  // not\n  \"\"\"#\n", 1},
		{"raw multiline string with quotes inside", "let u = ##\"\"\"\n  \"\"\" // not\n  \"\"\"#\n  \"\"\"##\n", "let u = ##\"\"\"\n  \"\"\" // not\n  \"\"\"#\n  \"\"\"##\n", 0},
		{"interpolation holding parens and a string", "let u = \"a \\(f(\"x)//\", (1 + 2))) b\" // c\n", "let u = \"a \\(f(\"x)//\", (1 + 2))) b\"\n", 1},
		{"interpolation holding a nested interpolated string", "let u = \"\\(\"\\(1)//\")\" // c\n", "let u = \"\\(\"\\(1)//\")\"\n", 1},
		{"two interpolations in one string", "let u = \"\\(a)//\\(b)\" // c\n", "let u = \"\\(a)//\\(b)\"\n", 1},
		{"comment inside an interpolation", "let u = \"\\(x /* c */)\"\n", "let u = \"\\(x )\"\n", 1},
		{"regex literal holding double slash", "let r = #/a//b\\/c/# // c\n", "let r = #/a//b\\/c/#\n", 1},
		{"regex literal with two hashes", "let r = ##/a/#b/## // c\n", "let r = ##/a/#b/##\n", 1},
		{"multiline regex literal", "let r = #/\n  a // not\n  /# // c\n", "let r = #/\n  a // not\n  /#\n", 1},
		{"raw string interpolation", "let u = ##\"x \\##(f(\"a\")) // in\"## // c\n", "let u = ##\"x \\##(f(\"a\")) // in\"##\n", 1},
		{"raw string plain backslash paren is text", "let u = #\"\\(notInterpolated // text\"# // c\n", "let u = #\"\\(notInterpolated // text\"#\n", 1},
		{"hash directives are code", "#if DEBUG // c\nlet a = 1\n#endif\n", "#if DEBUG\nlet a = 1\n#endif\n", 1},
		{"division then comment", "let a = b / c // c\n", "let a = b / c\n", 1},
		{"operator running into a comment", "let a = b +// c\n  c\n", "let a = b +\n  c\n", 1},
		{"adjacent block comments are one run", "let a = 1 /* x */ /* y */\n", "let a = 1\n", 1},
		{"comment at end of file without newline", "let a = 1\n// c", "let a = 1\n", 1},
		{"crlf line comment", "let a = 1 // c\r\nlet b = 2\r\n", "let a = 1\r\nlet b = 2\r\n", 1},
		{"no comment is no change", "let a = \"//\"\n", "let a = \"//\"\n", 0},
		{"tools version on line 1 is kept", "// swift-tools-version: 6.0\n// other\nimport PackageDescription\n", "// swift-tools-version: 6.0\nimport PackageDescription\n", 1},
		{"tools version without space is kept", "// swift-tools-version:5.9.2\nlet a = 1\n", "// swift-tools-version:5.9.2\nlet a = 1\n", 0},
		{"tools version with crlf is kept", "// swift-tools-version: 6.0\r\nlet a = 1 // c\r\n", "// swift-tools-version: 6.0\r\nlet a = 1\r\n", 1},
		{"tools version on line 2 is a comment", "\n// swift-tools-version: 6.0\nlet a = 1\n", "\nlet a = 1\n", 1},
		{"a different line 1 comment is not kept", "// swift-tools-version is great\nlet a = 1\n", "let a = 1\n", 1},
		{"tools version with trailing text is not kept", "// swift-tools-version: 6.0 beta\nlet a = 1\n", "let a = 1\n", 1},
		{"blank line pair around a comment collapses", "let a = 1\n\n// c\n\nlet b = 2\n", "let a = 1\n\nlet b = 2\n", 1},
		{"blank line pair around a run of comments collapses", "let a = 1\n\n// c\n// d\n\nlet b = 2\n", "let a = 1\n\nlet b = 2\n", 2},
		{"comment before blank keeps the one blank", "let a = 1\n// c\n\nlet b = 2\n", "let a = 1\n\nlet b = 2\n", 1},
		{"leading comment before a blank line leaves no leading blank", "// c\n\nlet a = 1\n", "let a = 1\n", 1},
		{"trailing comment after a blank line leaves no trailing blank", "let a = 1\n\n// c\n", "let a = 1\n", 1},
		{"block comment spanning lines inside code keeps the line break", "let a = 1 /* x\ny */ + 2\n", "let a = 1\n+ 2\n", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, n := stripSwift(t, tc.src)
			if got != tc.want || n != tc.count {
				t.Fatalf("strip(%q) = %q, %d comments; want %q, %d", tc.src, got, n, tc.want, tc.count)
			}
			again, more := stripSwift(t, got)
			if again != got || more != 0 {
				t.Fatalf("strip is not idempotent: second pass gave %q, %d comments", again, more)
			}
		})
	}
}

func TestSwiftCommentsReportTheLineOfEachCommentRun(t *testing.T) {
	src := []byte("let a = 1\n// one\n// two\nlet b = \"//\" /* x\ny */\n")
	lines, err := reportedLines(swiftKind, src)
	if err != nil {
		t.Fatalf("reportedLines: %v", err)
	}
	want := []int{2, 3, 4}
	if len(lines) != len(want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("lines = %v, want %v", lines, want)
		}
	}
}

func TestSwiftLexerRefusesWhatItCannotLex(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"unterminated block comment", "let a = 1\n/* /* x */\n", "unterminated block comment at line 2"},
		{"unterminated string", "let a = \"x\nlet b = 2\n", "unterminated string literal at line 1"},
		{"unterminated string at end of file", "let a = \"x", "unterminated string literal at line 1"},
		{"unterminated multiline string", "let a = \"\"\"\nx\n\"\"", "unterminated string literal at line 1"},
		{"raw string closed with too few hashes", "let a = ##\"x\"#\n", "unterminated string literal"},
		{"unterminated interpolation", "let a = \"\\(f(1)\"\n", "unterminated"},
		{"unterminated regex literal", "let r = #/a\nlet b = 1/#\n", "unterminated regex literal at line 1"},
		{"regex literal closed with too few hashes", "let r = ##/a/#\n", "unterminated regex literal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := swiftComments([]byte(tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("swiftComments(%q) error = %v, want one containing %q", tc.src, err, tc.want)
			}
		})
	}
}

func TestSwiftStripRefusesACommentThatWasTheOnlySeparatorBetweenTwoWords(t *testing.T) {
	if _, _, err := strip([]byte("let a = b/**/c\n"), swiftKind); err == nil {
		t.Fatal("want error when removing the comment would join two tokens, got nil")
	}
}

func TestSwiftCommentFreeTokensEqual(t *testing.T) {
	cases := []struct {
		name          string
		before, after string
		wantErr       bool
	}{
		{"comments and whitespace are ignored", "let a = 1 // c\n", "let a=1\n", false},
		{"blank lines are ignored", "a\n\n\nb\n", "a\nb\n", false},
		{"a changed value is caught", "let a = 1\n", "let a = 2\n", true},
		{"a changed string is caught", "let a = \"x // y\"\n", "let a = \"x\"\n", true},
		{"a changed interpolation is caught", "let a = \"\\(x)\"\n", "let a = \"\\(y)\"\n", true},
		{"joined operators are caught", "a + /**/ + b\n", "a ++ b\n", true},
		{"a lost line break is caught", "a\nb\n", "a b\n", true},
		{"a dropped tools version is caught", "// swift-tools-version: 6.0\nlet a = 1\n", "let a = 1\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := swiftCommentFreeTokensEqual([]byte(tc.before), []byte(tc.after))
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSwiftCommentsRepoWideTrackedFiles(t *testing.T) {
	assertStripsToACleanEquivalent(t, swiftKind, trackedFilesMatching(t, swiftKind))
}

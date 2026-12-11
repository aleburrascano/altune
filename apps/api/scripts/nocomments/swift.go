package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

var swiftKind = kind{
	name:     "swift",
	match:    matchSwiftFile,
	comments: swiftComments,
	same:     swiftCommentFreeTokensEqual,
}

var swiftToolsVersionLine = regexp.MustCompile(`^// swift-tools-version: *\d+(\.\d+){0,2}[ \t]*$`)

func matchSwiftFile(path string, _ []byte) bool {
	return strings.HasSuffix(path, ".swift")
}

type swiftLexer struct {
	src    []byte
	pos    int
	tokens []scanToken
}

func swiftTokens(src []byte) ([]scanToken, error) {
	lx := &swiftLexer{src: src}
	lx.keepToolsVersion()
	if err := lx.code(0); err != nil {
		return nil, err
	}
	return lx.tokens, nil
}

func (lx *swiftLexer) keepToolsVersion() {
	end := lineEndOffset(lx.src, 0)
	line := bytes.TrimSuffix(lx.src[:end], []byte{'\r'})
	if swiftToolsVersionLine.Match(line) {
		lx.emit(tokenCode, 0, len(line))
		lx.pos = len(line)
	}
}

func (lx *swiftLexer) emit(class tokenClass, start, end int) {
	lx.tokens = append(lx.tokens, scanToken{class, lx.src[start:end], start})
}

func (lx *swiftLexer) fail(what string, at int) error {
	return fmt.Errorf("lex swift: %s at line %d", what, bytes.Count(lx.src[:at], []byte{'\n'})+1)
}

func (lx *swiftLexer) startsWith(prefix string) bool {
	return bytes.HasPrefix(lx.src[lx.pos:], []byte(prefix))
}

func (lx *swiftLexer) code(closer byte) error {
	depth := 0
	for lx.pos < len(lx.src) {
		c := lx.src[lx.pos]
		var err error
		switch {
		case c == '\n' || c == '\r':
			lx.newline()
		case isSwiftSpace(c):
			lx.run(tokenSpace, isSwiftSpace)
		case lx.startsWith("//"):
			lx.lineComment()
		case lx.startsWith("/*"):
			err = lx.blockComment()
		case c == '#':
			err = lx.hashed()
		case c == '"':
			err = lx.str(lx.pos, 0)
		case c == '(':
			depth++
			lx.single()
		case c == ')':
			if closer == ')' && depth == 0 {
				return nil
			}
			depth--
			lx.single()
		case isSwiftIdent(c):
			lx.run(tokenCode, isSwiftIdent)
		case isSwiftOperator(c):
			lx.operator()
		default:
			lx.single()
		}
		if err != nil {
			return err
		}
	}
	if closer != 0 {
		return lx.fail("unterminated string interpolation", len(lx.src))
	}
	return nil
}

func (lx *swiftLexer) newline() {
	start := lx.pos
	if lx.src[lx.pos] == '\r' && lx.startsWith("\r\n") {
		lx.pos++
	}
	lx.pos++
	lx.emit(tokenNewline, start, lx.pos)
}

func (lx *swiftLexer) single() {
	lx.pos++
	lx.emit(tokenCode, lx.pos-1, lx.pos)
}

func (lx *swiftLexer) run(class tokenClass, in func(byte) bool) {
	start := lx.pos
	for lx.pos < len(lx.src) && in(lx.src[lx.pos]) {
		lx.pos++
	}
	lx.emit(class, start, lx.pos)
}

func (lx *swiftLexer) operator() {
	start := lx.pos
	lx.pos++
	for lx.pos < len(lx.src) && isSwiftOperator(lx.src[lx.pos]) && !lx.startsWith("//") && !lx.startsWith("/*") {
		lx.pos++
	}
	lx.emit(tokenCode, start, lx.pos)
}

func (lx *swiftLexer) lineComment() {
	start := lx.pos
	for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' && lx.src[lx.pos] != '\r' {
		lx.pos++
	}
	lx.emit(tokenComment, start, lx.pos)
}

func (lx *swiftLexer) blockComment() error {
	start := lx.pos
	lx.pos += 2
	depth := 1
	for depth > 0 {
		switch {
		case lx.pos >= len(lx.src):
			return lx.fail("unterminated block comment", start)
		case lx.startsWith("/*"):
			depth++
			lx.pos += 2
		case lx.startsWith("*/"):
			depth--
			lx.pos += 2
		default:
			lx.pos++
		}
	}
	class := tokenComment
	if bytes.ContainsAny(lx.src[start:lx.pos], "\r\n") {
		class = tokenCommentNewline
	}
	lx.emit(class, start, lx.pos)
	return nil
}

func (lx *swiftLexer) hashed() error {
	start := lx.pos
	hashes := 0
	for lx.pos < len(lx.src) && lx.src[lx.pos] == '#' {
		hashes++
		lx.pos++
	}
	switch {
	case lx.startsWith(`"`):
		return lx.str(start, hashes)
	case lx.startsWith("/"):
		return lx.regex(start, hashes)
	}
	lx.pos = start
	lx.single()
	return nil
}

func (lx *swiftLexer) regex(start, hashes int) error {
	lx.pos++
	multiline := lx.pos < len(lx.src) && (lx.src[lx.pos] == '\n' || lx.src[lx.pos] == '\r')
	closer := "/" + strings.Repeat("#", hashes)
	for lx.pos < len(lx.src) {
		switch {
		case lx.startsWith(closer):
			lx.pos += len(closer)
			lx.emit(tokenCode, start, lx.pos)
			return nil
		case lx.src[lx.pos] == '\\':
			lx.pos += 2
		case !multiline && (lx.src[lx.pos] == '\n' || lx.src[lx.pos] == '\r'):
			return lx.fail("unterminated regex literal", start)
		default:
			lx.pos++
		}
	}
	return lx.fail("unterminated regex literal", start)
}

func (lx *swiftLexer) str(start, hashes int) error {
	multiline := lx.startsWith(`"""`)
	quotes := 1
	if multiline {
		quotes = 3
	}
	lx.pos += quotes
	closer := strings.Repeat(`"`, quotes) + strings.Repeat("#", hashes)
	escape := `\` + strings.Repeat("#", hashes)
	segment := start
	for lx.pos < len(lx.src) {
		switch {
		case lx.startsWith(closer):
			lx.pos += len(closer)
			lx.emit(tokenCode, segment, lx.pos)
			return nil
		case lx.startsWith(escape):
			lx.pos += len(escape)
			if err := lx.escaped(&segment); err != nil {
				return err
			}
		case !multiline && (lx.src[lx.pos] == '\n' || lx.src[lx.pos] == '\r'):
			return lx.fail("unterminated string literal", start)
		default:
			lx.pos++
		}
	}
	return lx.fail("unterminated string literal", start)
}

func (lx *swiftLexer) escaped(segment *int) error {
	if !lx.startsWith("(") {
		lx.pos++
		return nil
	}
	lx.pos++
	lx.emit(tokenCode, *segment, lx.pos)
	if err := lx.code(')'); err != nil {
		return err
	}
	*segment = lx.pos
	lx.pos++
	return nil
}

func isSwiftSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\f' || c == '\v' || c == 0
}

func isSwiftIdent(c byte) bool {
	return c >= 0x80 || c == '_' || c == '$' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSwiftOperator(c byte) bool {
	return strings.IndexByte("/=-+!*%<>&|^~?.", c) >= 0
}

func swiftComments(src []byte) ([]span, error) {
	tokens, err := swiftTokens(src)
	if err != nil {
		return nil, err
	}
	var spans []span
	for _, r := range mergeInlineRuns(src, commentRanges(tokens)) {
		spans = append(spans, blockCommentSpansKeepingNewline(src, r.start, r.end)...)
	}
	return swiftWithoutDoubleBlankLines(src, spans), nil
}

func swiftWithoutDoubleBlankLines(src []byte, spans []span) []span {
	out := append([]span(nil), spans...)
	for i := range out {
		if !isWholeLines(src, out[i]) || (i+1 < len(out) && out[i+1].start == out[i].end) {
			continue
		}
		first := i
		for first > 0 && isWholeLines(src, out[first-1]) && out[first-1].end == out[first].start {
			first--
		}
		out[first].start, out[i].end = collapseBlankAround(src, out[first].start, out[i].end)
	}
	return out
}

func collapseBlankAround(src []byte, start, end int) (int, int) {
	if start != 0 && !isBlank(previousLine(src, start)) {
		return start, end
	}
	switch {
	case end >= len(src):
		if start > 0 {
			start = lineStartOffset(src, start-1)
		}
	case isBlank(src[end:lineEndOffset(src, end)]):
		end = nextLineStart(src, lineEndOffset(src, end))
	}
	return start, end
}

func previousLine(src []byte, offset int) []byte {
	return src[lineStartOffset(src, offset-1) : offset-1]
}

func isWholeLines(src []byte, s span) bool {
	return (s.start == 0 || src[s.start-1] == '\n') && (s.end == len(src) || src[s.end-1] == '\n')
}

func swiftCommentFreeTokensEqual(before, after []byte) error {
	beforeTokens, err := swiftTokens(before)
	if err != nil {
		return fmt.Errorf("lex original: %w", err)
	}
	afterTokens, err := swiftTokens(after)
	if err != nil {
		return fmt.Errorf("lex stripped: %w", err)
	}
	return significantTokensEqual(beforeTokens, afterTokens)
}

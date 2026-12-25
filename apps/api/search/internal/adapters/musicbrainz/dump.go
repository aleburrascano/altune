package musicbrainz

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"archive/tar"
	"bufio"
	"compress/bzip2"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	_ ports.CatalogDump = (*Dump)(nil)

	ErrDumpClientRequired = errors.New("musicbrainz dump: an HTTP client is required")
	ErrDumpBaseRequired   = errors.New("musicbrainz dump: the base address of the full exports is required")
	ErrDumpBadLine        = errors.New("musicbrainz dump: a line has the wrong number of columns")
	ErrDumpIncomplete     = errors.New("musicbrainz dump: an archive lacks its sequence numbers")
)

const (
	DumpBase       = "https://data.metabrainz.org/pub/musicbrainz/data/fullexport/"
	dumpLatest     = "LATEST"
	dumpCore       = "mbdump.tar.bz2"
	dumpDerived    = "mbdump-derived.tar.bz2"
	dumpTables     = "mbdump/"
	schemaFile     = "SCHEMA_SEQUENCE"
	sequenceFile   = "REPLICATION_SEQUENCE"
	timestampFile  = "TIMESTAMP"
	copyNull       = `\N`
	timestampForm  = "2006-01-02 15:04:05.999999-07"
	maxLineBytes   = 64 << 20
	firstLineBytes = 64 << 10
)

var dumpColumns = map[string][]string{
	"area": {
		"id", "gid", "name", "type", "edits_pending", "last_updated", "begin_date_year", "begin_date_month", "begin_date_day",
		"end_date_year", "end_date_month", "end_date_day", "ended", "comment",
	},
	"artist": {
		"id", "gid", "name", "sort_name", "begin_date_year", "begin_date_month", "begin_date_day", "end_date_year", "end_date_month",
		"end_date_day", "type", "area", "gender", "comment", "edits_pending", "last_updated", "ended", "begin_area", "end_area",
	},
	"artist_credit_name":                {"artist_credit", "position", "artist", "name", "join_phrase"},
	"artist_meta":                       {"id", "rating", "rating_count"},
	"artist_tag":                        {"artist", "tag", "count", "last_updated"},
	"genre":                             {"id", "gid", "name", "comment", "edits_pending", "last_updated"},
	"l_artist_url":                      {"id", "link", "entity0", "entity1", "edits_pending", "last_updated", "link_order", "entity0_credit", "entity1_credit"},
	"release_group":                     {"id", "gid", "name", "artist_credit", "type", "comment", "edits_pending", "last_updated"},
	"release_group_meta":                {"id", "release_count", "first_release_date_year", "first_release_date_month", "first_release_date_day", "rating", "rating_count"},
	"release_group_primary_type":        {"id", "name", "parent", "child_order", "description", "gid"},
	"release_group_secondary_type":      {"id", "name", "parent", "child_order", "description", "gid"},
	"release_group_secondary_type_join": {"release_group", "secondary_type", "created"},
	"release_group_tag":                 {"release_group", "tag", "count", "last_updated"},
	"tag":                               {"id", "name", "ref_count"},
	"url":                               {"id", "gid", "url", "edits_pending", "last_updated"},
}

type Dump struct {
	client *http.Client
	base   string
}

func NewDump(client *http.Client, base string) (*Dump, error) {
	switch {
	case client == nil:
		return nil, ErrDumpClientRequired
	case strings.TrimSpace(base) == "":
		return nil, ErrDumpBaseRequired
	}
	return &Dump{client: client, base: base}, nil
}

func (d *Dump) Stream(ctx context.Context, visit func(table string, row catalog.Row) error) (catalog.Origin, error) {
	latest, err := d.latest(ctx)
	if err != nil {
		return catalog.Origin{}, err
	}
	seen := map[string]bool{}
	core, err := d.archive(ctx, latest+"/"+dumpCore, seen, visit)
	if err != nil {
		return catalog.Origin{}, err
	}
	derived, err := d.archive(ctx, latest+"/"+dumpDerived, seen, visit)
	if err != nil {
		return catalog.Origin{}, err
	}
	if core != derived {
		return catalog.Origin{}, fmt.Errorf("%w: the core dump is at %+v and the derived dump at %+v", ErrDumpIncomplete, core, derived)
	}
	for table := range dumpColumns {
		if !seen[table] {
			return catalog.Origin{}, fmt.Errorf("%w: no %s table", ErrDumpIncomplete, table)
		}
	}
	return core, nil
}

func (d *Dump) latest(ctx context.Context) (string, error) {
	body, err := d.get(ctx, dumpLatest)
	if err != nil {
		return "", err
	}
	defer func() { _ = body.Close() }()
	text, err := io.ReadAll(io.LimitReader(body, firstLineBytes))
	if err != nil {
		return "", fmt.Errorf("musicbrainz dump: read %s: %w", dumpLatest, err)
	}
	name := strings.TrimSpace(string(text))
	if name == "" || strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("%w: %s names no dump", ErrDumpIncomplete, dumpLatest)
	}
	return name, nil
}

func (d *Dump) get(ctx context.Context, path string) (io.ReadCloser, error) {
	address := strings.TrimSuffix(d.base, "/") + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("musicbrainz dump: ask %s: %w", address, err)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("musicbrainz dump: ask %s: %w", address, err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("musicbrainz dump: %s answered %d", address, resp.StatusCode)
	}
	return resp.Body, nil
}

func (d *Dump) archive(ctx context.Context, path string, seen map[string]bool, visit func(string, catalog.Row) error) (catalog.Origin, error) {
	body, err := d.get(ctx, path)
	if err != nil {
		return catalog.Origin{}, err
	}
	defer func() { _ = body.Close() }()
	var marks sequenceMarks
	files := tar.NewReader(bzip2.NewReader(bufio.NewReader(body)))
	for {
		header, err := files.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return catalog.Origin{}, fmt.Errorf("musicbrainz dump: read %s: %w", path, err)
		}
		if err := d.member(header.Name, files, &marks, seen, visit); err != nil {
			return catalog.Origin{}, fmt.Errorf("musicbrainz dump: %s: %w", path, err)
		}
	}
	return marks.origin()
}

func (d *Dump) member(name string, file io.Reader, marks *sequenceMarks, seen map[string]bool, visit func(string, catalog.Row) error) error {
	if marks.read(name, file) {
		return marks.err
	}
	table, ok := strings.CutPrefix(name, dumpTables)
	if !ok {
		return nil
	}
	columns, kept := dumpColumns[table]
	if !kept {
		return nil
	}
	seen[table] = true
	return streamRows(table, columns, file, visit)
}

func streamRows(table string, columns []string, file io.Reader, visit func(string, catalog.Row) error) error {
	lines := bufio.NewScanner(file)
	lines.Buffer(make([]byte, firstLineBytes), maxLineBytes)
	for n := 1; lines.Scan(); n++ {
		row, err := copyRow(columns, lines.Text())
		if err != nil {
			return fmt.Errorf("%w: %s line %d", err, table, n)
		}
		if err := visit(table, row); err != nil {
			return err
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read %s: %w", table, err)
	}
	return nil
}

func copyRow(columns []string, line string) (catalog.Fields, error) {
	values := strings.Split(line, "\t")
	if len(values) != len(columns) {
		return nil, fmt.Errorf("%w: %d of %d", ErrDumpBadLine, len(values), len(columns))
	}
	row := make(catalog.Fields, len(columns))
	for i, column := range columns {
		row[column] = copyValue(values[i])
	}
	return row, nil
}

func copyValue(text string) catalog.Value {
	if text == copyNull {
		return catalog.Null
	}
	if !strings.Contains(text, `\`) {
		return catalog.Text(text)
	}
	var out strings.Builder
	escaped := false
	for _, r := range text {
		switch {
		case escaped:
			out.WriteRune(copyEscape(r))
			escaped = false
		case r == '\\':
			escaped = true
		default:
			out.WriteRune(r)
		}
	}
	return catalog.Text(out.String())
}

func copyEscape(r rune) rune {
	switch r {
	case 't':
		return '\t'
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	case 'v':
		return '\v'
	}
	return r
}

type sequenceMarks struct {
	schema, replication int64
	at                  time.Time
	err                 error
}

func (m *sequenceMarks) read(name string, file io.Reader) bool {
	if name != schemaFile && name != sequenceFile && name != timestampFile {
		return false
	}
	text, err := io.ReadAll(io.LimitReader(file, firstLineBytes))
	if err != nil {
		m.err = fmt.Errorf("read %s: %w", name, err)
		return true
	}
	value := strings.TrimSpace(string(text))
	switch name {
	case schemaFile:
		m.schema, m.err = strconv.ParseInt(value, 10, 64)
	case sequenceFile:
		m.replication, m.err = strconv.ParseInt(value, 10, 64)
	default:
		m.at, m.err = time.Parse(timestampForm, value)
	}
	if m.err != nil {
		m.err = fmt.Errorf("%w: %s is %q", ErrDumpIncomplete, name, value)
	}
	return true
}

func (m *sequenceMarks) origin() (catalog.Origin, error) {
	schema, err := catalog.NewSequence(m.schema)
	if err != nil {
		return catalog.Origin{}, fmt.Errorf("%w: no %s", ErrDumpIncomplete, schemaFile)
	}
	replication, err := catalog.NewSequence(m.replication)
	if err != nil {
		return catalog.Origin{}, fmt.Errorf("%w: no %s", ErrDumpIncomplete, sequenceFile)
	}
	if m.at.IsZero() {
		return catalog.Origin{}, fmt.Errorf("%w: no %s", ErrDumpIncomplete, timestampFile)
	}
	return catalog.Origin{Schema: schema, Replication: replication, SourceAt: m.at.UTC()}, nil
}

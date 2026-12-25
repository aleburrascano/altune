package musicbrainz

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var (
	_ ports.CatalogFeed = (*Replication)(nil)

	ErrReplicationClientRequired = errors.New("musicbrainz replication: an HTTP client is required")
	ErrReplicationBaseRequired   = errors.New("musicbrainz replication: the base address of the packets is required")
	ErrReplicationTokenRequired  = errors.New("musicbrainz replication: a replication token is required")
	errPacketBadLine             = errors.New("a packet line has the wrong number of columns")
	errPacketKeys                = errors.New("a kept table's key columns are not the mirror's")
)

const (
	ReplicationBase    = "https://metabrainz.org/api/musicbrainz/"
	pendingData        = "mbdump/pending_data"
	pendingKeys        = "mbdump/pending_keys"
	pendingDataColumns = 7
	pendingKeysColumns = 2
	maskedToken        = "***"
)

type Replication struct {
	client *http.Client
	base   string
	token  string
}

func NewReplication(client *http.Client, base, token string) (*Replication, error) {
	switch {
	case client == nil:
		return nil, ErrReplicationClientRequired
	case strings.TrimSpace(base) == "":
		return nil, ErrReplicationBaseRequired
	case strings.TrimSpace(token) == "":
		return nil, ErrReplicationTokenRequired
	}
	return &Replication{client: client, base: strings.TrimSuffix(base, "/") + "/", token: token}, nil
}

func (r *Replication) Packet(ctx context.Context, n catalog.Sequence) (catalog.Packet, error) {
	name := fmt.Sprintf("replication-%d-v2.tar.bz2", n)
	shown := r.base + name + "?token=" + maskedToken
	packet, err := r.fetch(ctx, name, n)
	if err != nil {
		return catalog.Packet{}, fmt.Errorf("musicbrainz replication: %s: %w", shown, err)
	}
	return packet, nil
}

func (r *Replication) fetch(ctx context.Context, name string, n catalog.Sequence) (catalog.Packet, error) {
	address := r.base + name + "?" + url.Values{"token": {r.token}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return catalog.Packet{}, errors.New("the address does not parse")
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return catalog.Packet{}, errors.New("the request failed: " + r.masked(err.Error()))
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return catalog.Packet{}, catalog.ErrPacketNotYet
	case http.StatusUnauthorized, http.StatusForbidden:
		return catalog.Packet{}, fmt.Errorf("%w: answered %d", catalog.ErrFeedRefused, resp.StatusCode)
	default:
		return catalog.Packet{}, fmt.Errorf("answered %d", resp.StatusCode)
	}
	return readPacket(resp.Body, n)
}

func (r *Replication) masked(text string) string {
	return strings.NewReplacer(r.token, maskedToken, url.QueryEscape(r.token), maskedToken).Replace(text)
}

type packetFiles struct {
	marks   sequenceMarks
	changes []catalog.Change
	rowsErr error
	keysErr error
}

func (p *packetFiles) read(name string, file io.Reader) error {
	if p.marks.read(name, file) {
		return p.marks.err
	}
	switch name {
	case pendingData:
		p.changes, p.rowsErr = readChanges(file)
	case pendingKeys:
		p.keysErr = checkKeys(file)
	}
	return nil
}

func readPacket(body io.Reader, n catalog.Sequence) (catalog.Packet, error) {
	var packet packetFiles
	files := tar.NewReader(bzip2.NewReader(bufio.NewReader(body)))
	for {
		header, err := files.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return catalog.Packet{}, fmt.Errorf("read the archive: %w", err)
		}
		if err := packet.read(header.Name, files); err != nil {
			return catalog.Packet{}, err
		}
	}
	origin, err := packet.marks.origin()
	if err != nil {
		return catalog.Packet{}, err
	}
	if origin.Replication != n {
		return catalog.Packet{}, fmt.Errorf("the packet holds sequence %d", origin.Replication)
	}
	if packet.keysErr != nil {
		return catalog.Packet{}, packet.keysErr
	}
	if packet.rowsErr != nil {
		return catalog.Packet{}, packet.rowsErr
	}
	return catalog.Packet{Origin: origin, Changes: packet.changes}, nil
}

func packetLines(file io.Reader, columns int, read func(n int, values []string) error) error {
	lines := bufio.NewScanner(file)
	lines.Buffer(make([]byte, firstLineBytes), maxLineBytes)
	for n := 1; lines.Scan(); n++ {
		values := strings.Split(lines.Text(), "\t")
		if len(values) != columns {
			return fmt.Errorf("%w: line %d", errPacketBadLine, n)
		}
		for i, v := range values {
			values[i] = copyValue(v).Text
		}
		if err := read(n, values); err != nil {
			return err
		}
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read the packet's lines: %w", err)
	}
	return nil
}

func checkKeys(keys io.Reader) error {
	return packetLines(keys, pendingKeysColumns, func(_ int, values []string) error {
		table, ok := catalog.TableNamed(tableName(values[0]))
		if !ok {
			return nil
		}
		keys := strings.Split(strings.Trim(values[1], "{}"), ",")
		if !slices.Equal(keys, table.Key) {
			return fmt.Errorf("%w: %s keyed by %s, the mirror by %s", errPacketKeys, table.Name, strings.Join(keys, ","), strings.Join(table.Key, ","))
		}
		return nil
	})
}

func readChanges(rows io.Reader) ([]catalog.Change, error) {
	var changes []catalog.Change
	err := packetLines(rows, pendingDataColumns, func(n int, values []string) error {
		change, err := changeOf(values)
		if err != nil {
			return fmt.Errorf("pending data line %d: %w", n, err)
		}
		changes = append(changes, change)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return changes, nil
}

func changeOf(values []string) (catalog.Change, error) {
	seq, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		return catalog.Change{}, fmt.Errorf("seqid %q: %w", values[0], err)
	}
	op, err := catalog.ParseOp(values[2])
	if err != nil {
		return catalog.Change{}, err
	}
	transaction, err := strconv.ParseInt(values[3], 10, 64)
	if err != nil {
		return catalog.Change{}, fmt.Errorf("xid %q: %w", values[3], err)
	}
	change := catalog.Change{Seq: seq, Transaction: transaction, Table: tableName(values[1]), Op: op}
	if err := readRow(values[4], &change.Old); err != nil {
		return catalog.Change{}, fmt.Errorf("olddata: %w", err)
	}
	if err := readRow(values[5], &change.New); err != nil {
		return catalog.Change{}, fmt.Errorf("newdata: %w", err)
	}
	return change, nil
}

func readRow(text string, into *catalog.Fields) error {
	if text == "" {
		return nil
	}
	row, err := jsonRow(text)
	if err != nil {
		return err
	}
	*into = row
	return nil
}

func tableName(quoted string) string {
	schema, table, ok := strings.Cut(strings.ReplaceAll(quoted, `"`, ""), ".")
	if !ok {
		return schema
	}
	if schema == string(core.ProviderMusicBrainz) {
		return table
	}
	return schema + "." + table
}

func jsonRow(text string) (catalog.Fields, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var raw map[string]json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return nil, fmt.Errorf("parse the row: %w", err)
	}
	row := make(catalog.Fields, len(raw))
	for column, value := range raw {
		v, err := jsonValue(value)
		if err != nil {
			return nil, fmt.Errorf("column %s: %w", column, err)
		}
		row[column] = v
	}
	return row, nil
}

func jsonValue(raw json.RawMessage) (catalog.Value, error) {
	switch text := string(bytes.TrimSpace(raw)); {
	case text == "null":
		return catalog.Null, nil
	case text == "true":
		return catalog.Text("t"), nil
	case text == "false":
		return catalog.Text("f"), nil
	case strings.HasPrefix(text, `"`):
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return catalog.Value{}, fmt.Errorf("parse a text: %w", err)
		}
		return catalog.Text(s), nil
	default:
		return catalog.Text(text), nil
	}
}

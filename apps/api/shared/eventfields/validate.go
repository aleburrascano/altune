package eventfields

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ViolationError struct {
	Path    string
	Problem string
}

func (v *ViolationError) Error() string {
	return "payload." + v.Path + " " + v.Problem
}

func Check(event string, payload map[string]json.RawMessage) error {
	declared, known := specs[event]
	if !known {
		return nil
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		field, found := lookup(declared, key)
		if !found {
			continue
		}
		if err := checkValue(field, key, payload[key]); err != nil {
			return err
		}
	}
	return nil
}

func lookup(declared []Field, key string) (Field, bool) {
	if field, found := declaredField(declared, key); found {
		return field, true
	}
	return declaredField(implicitFields, key)
}

func declaredField(fields []Field, key string) (Field, bool) {
	for _, field := range fields {
		if field.Name == key {
			return field, true
		}
	}
	return Field{}, false
}

func checkValue(field Field, path string, raw json.RawMessage) error {
	trimmed := bytes.TrimSpace(raw)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if problem := problemWith(field, trimmed); problem != "" {
		return &ViolationError{Path: path, Problem: problem}
	}
	if field.Kind != Rows {
		return nil
	}
	return checkRows(field, path, trimmed)
}

func problemWith(field Field, raw []byte) string {
	switch field.Kind {
	case Boolean:
		return booleanProblem(raw)
	case Integer, Number:
		return numberProblem(field, raw)
	case Enum:
		return enumProblem(field, raw)
	case ID:
		return idProblem(field, raw)
	case ServerKey:
		return serverKeyProblem(field, raw)
	case Diagnostic:
		return diagnosticProblem(field, raw)
	case Rows:
		return ""
	}
	return "has an unknown type"
}

func booleanProblem(raw []byte) string {
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		return "must be true or false"
	}
	return ""
}

func numberProblem(field Field, raw []byte) string {
	var number json.Number
	if json.Unmarshal(raw, &number) != nil || raw[0] == '"' {
		return "must be a number"
	}
	value, err := strconv.ParseFloat(number.String(), 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return "must be a number"
	}
	if field.Kind == Integer && value != math.Trunc(value) {
		return "must be a whole number"
	}
	if value < field.Min || value > field.Max {
		return fmt.Sprintf("must be from %s to %s", plain(field.Min), plain(field.Max))
	}
	return ""
}

func plain(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func enumProblem(field Field, raw []byte) string {
	var value string
	if json.Unmarshal(raw, &value) != nil || !slices.Contains(field.Values, value) {
		return "must be one of the declared values"
	}
	return ""
}

func idProblem(field Field, raw []byte) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "must be an id"
	}
	if len(value) > field.MaxLength {
		return fmt.Sprintf("must be at most %d characters", field.MaxLength)
	}
	for i := range len(value) {
		if !idByte(value[i]) {
			return "must hold only letters, digits and _ . : ~ / ( ) [ ] * -"
		}
	}
	return ""
}

func idByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		return true
	}
	return strings.IndexByte("_.:~/()[]*-", b) >= 0
}

func serverKeyProblem(field Field, raw []byte) string {
	var value string
	if json.Unmarshal(raw, &value) != nil || strings.ContainsFunc(value, unicode.IsControl) {
		return "must be text without control characters"
	}
	if utf8.RuneCountInString(value) > field.MaxLength {
		return fmt.Sprintf("must be at most %d characters", field.MaxLength)
	}
	return ""
}

func diagnosticProblem(field Field, raw []byte) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "must be text"
	}
	if utf8.RuneCountInString(value) > field.MaxLength {
		return fmt.Sprintf("must be at most %d characters", field.MaxLength)
	}
	return ""
}

func checkRows(field Field, path string, raw []byte) error {
	var rows []json.RawMessage
	if json.Unmarshal(raw, &rows) != nil {
		return &ViolationError{Path: path, Problem: "must be a list"}
	}
	if len(rows) > field.MaxRows {
		return &ViolationError{Path: path, Problem: fmt.Sprintf("must hold at most %d rows", field.MaxRows)}
	}
	for index, row := range rows {
		if err := checkRow(field, fmt.Sprintf("%s[%d]", path, index), row); err != nil {
			return err
		}
	}
	return nil
}

func checkRow(field Field, path string, raw json.RawMessage) error {
	var row map[string]json.RawMessage
	if json.Unmarshal(raw, &row) != nil || row == nil {
		return &ViolationError{Path: path, Problem: "must be an object"}
	}
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		sub, found := declaredField(field.Rows, key)
		if !found {
			continue
		}
		if err := checkValue(sub, path+"."+key, row[key]); err != nil {
			return err
		}
	}
	return nil
}

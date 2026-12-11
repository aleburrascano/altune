package nearmiss

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func DecodeOutsideHandler(r *http.Request) (map[string]string, error) {
	var in map[string]string
	err := json.NewDecoder(r.Body).Decode(&in)
	return in, err
}

func DecodeAString(raw string) (map[string]string, error) {
	var in map[string]string
	err := json.NewDecoder(strings.NewReader(raw)).Decode(&in)
	return in, err
}

func ReadAFile(reader io.Reader) ([]byte, error) {
	return io.ReadAll(reader)
}

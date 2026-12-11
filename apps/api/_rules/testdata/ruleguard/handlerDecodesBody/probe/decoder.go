package probe

import (
	"encoding/json"
	"net/http"
)

func Create(r *http.Request) (map[string]string, error) {
	var in map[string]string
	err := json.NewDecoder(r.Body).Decode(&in)
	return in, err
}

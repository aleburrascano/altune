package jsonlines_test

import (
	"altune/api/cmd/api/commands/jsonlines"
	"errors"
	"strings"
	"testing"
)

type item struct {
	N int `json:"n"`
}

func TestRead_ReturnsEachLineAndSkipsBlankOnes(t *testing.T) {
	got, err := jsonlines.Read[item](strings.NewReader("{\"n\":1}\n\n{\"n\":2}\n"))
	if err != nil || len(got) != 2 || got[1].N != 2 {
		t.Fatalf("Read = %v, %v; want two items", got, err)
	}
}

func TestRead_NamesTheLineOfAMalformedOne(t *testing.T) {
	_, err := jsonlines.Read[item](strings.NewReader("{\"n\":1}\n{oops\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want it to name line 2", err)
	}
}

func TestRead_RefusesEmptyInput(t *testing.T) {
	if _, err := jsonlines.Read[item](strings.NewReader("")); !errors.Is(err, jsonlines.ErrEmpty) {
		t.Errorf("err = %v, want ErrEmpty", err)
	}
}

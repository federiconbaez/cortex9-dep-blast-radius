package search

import (
	"reflect"
	"testing"
)

var idx = Build(map[string]string{"A1": "Yerba Mate Suave", "B2": "Mate de calabaza", "C3": "Yerba con palo"})

func TestSingleWord(t *testing.T) {
	if got := idx.Query("mate"); !reflect.DeepEqual(got, []string{"A1", "B2"}) {
		t.Fatal(got)
	}
}

func TestAllWords(t *testing.T) {
	if got := idx.Query("yerba mate"); !reflect.DeepEqual(got, []string{"A1"}) {
		t.Fatal(got)
	}
}

func TestNoMatch(t *testing.T) {
	if got := idx.Query("bombilla"); len(got) != 0 {
		t.Fatal(got)
	}
}

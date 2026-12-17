package favorites

import (
	"testing"

	"radiogo/internal/radio"
)

func TestAddRemovePersist(t *testing.T) {
	dir := t.TempDir()

	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Add(radio.Station{ID: "1", Name: "One", URL: "http://x/1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(radio.Station{ID: "2", Name: "Two", URL: "http://x/2"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(radio.Station{ID: "1", Name: "One", URL: "http://x/1"}); err != nil {
		t.Fatal(err)
	}

	got := s.List()
	if len(got) != 2 || got[0].ID != "1" {
		t.Fatalf("unexpected list: %+v", got)
	}

	// Reopen: data must survive.
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.List()) != 2 {
		t.Fatalf("expected 2 persisted favorites, got %d", len(s2.List()))
	}

	if err := s2.Remove("1"); err != nil {
		t.Fatal(err)
	}
	if l := s2.List(); len(l) != 1 || l[0].ID != "2" {
		t.Fatalf("unexpected list after remove: %+v", l)
	}
}

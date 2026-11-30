package calc

import "testing"

type fakeStore struct{}

func (fakeStore) Get(key string) string { return key }

func TestLookup(t *testing.T) {
	if Lookup(fakeStore{}, "k") != "k" {
		t.Fatal("bad")
	}
}

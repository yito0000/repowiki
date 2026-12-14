package calls

import "testing"

// Store saves.
type Store interface{ Save() }

type memStore struct{}

func (memStore) Save() {}

type sqlStore struct{}

func (*sqlStore) Save() {}

// Run saves with the store.
func Run(s Store) {
	s.Save()
	helper()
	func() { helper() }()
}

func helper() {}

// Main wires the stores.
func Main() {
	Run(memStore{})
	Run(&sqlStore{})
}

// testStore wraps *testing.T so that tests in other packages can use it.
type testStore struct{ t *testing.T }

func (s testStore) Save() { s.t.Helper() }

// RunTest saves with the store for tests.
func RunTest(t *testing.T) {
	Run(testStore{t: t})
	testStore{t: t}.Save()
}

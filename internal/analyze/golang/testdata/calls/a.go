package calls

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

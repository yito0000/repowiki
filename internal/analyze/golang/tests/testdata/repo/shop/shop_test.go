package shop

type fakeStore struct{}

func (fakeStore) Save(Order) error { return nil }

// otherStore は引数の型が違うので Store を実装しない。
type otherStore struct{}

func (otherStore) Save(int64) error { return nil }

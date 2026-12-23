package api

import "net/http"

// One has one implementation.
type One interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type one struct{}

func NewOne() One { return one{} }

func (one) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list()
	case http.MethodPost:
		list()
	}
}

func list() {}

// Two has two implementations and is wider than http.Handler.
type Two interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
	Close() error
}

type TwoA struct{}
type TwoB struct{}

func (*TwoA) ServeHTTP(w http.ResponseWriter, r *http.Request) { listA() }
func (*TwoA) Close() error                                     { return nil }
func (*TwoB) ServeHTTP(w http.ResponseWriter, r *http.Request) { listB() }
func (*TwoB) Close() error                                     { return nil }

func listA() {}
func listB() {}

// TwoUnused implements Two but is never registered.
type TwoUnused struct{}

func (*TwoUnused) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (*TwoUnused) Close() error                                     { return nil }

// Same has the same methods as http.Handler and two implementations.
type Same interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type SameA struct{}
type SameB struct{}

func (SameA) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (SameB) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

// Embedded gets ServeHTTP from http.Handler.
type Embedded interface {
	http.Handler
	Name() string
}

type EmbeddedA struct{}
type EmbeddedB struct{}

func (EmbeddedA) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (EmbeddedA) Name() string                                     { return "a" }
func (EmbeddedB) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (EmbeddedB) Name() string                                     { return "b" }

// Converted is converted to http.Handler in a function without calls.
type Converted interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// Generic is registered in a method of a generic type.
type Generic interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// Aliased is registered through Alias.
type Aliased interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type Alias = Aliased

// Mocked has only a generated implementation.
type Mocked interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// Uncalled is never given a value.
type Uncalled interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

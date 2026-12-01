package api

import "net/http"

// One has one implementation.
type One interface {
	Post(w http.ResponseWriter, r *http.Request)
	Items(w http.ResponseWriter, r *http.Request)
}

type one struct{}

func NewOne() One { return one{} }

func (one) Post(w http.ResponseWriter, r *http.Request) {}

func (one) Items(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list()
	case http.MethodPost:
		list()
	}
}

func list() {}

// Two has two implementations.
type Two interface {
	Post(w http.ResponseWriter, r *http.Request)
}

type TwoA struct{}
type TwoB struct{}

func (*TwoA) Post(w http.ResponseWriter, r *http.Request) {}

func (*TwoB) Post(w http.ResponseWriter, r *http.Request) {}

// Mocked has only a generated implementation.
type Mocked interface {
	Post(w http.ResponseWriter, r *http.Request)
}

// Uncalled is never given a value.
type Uncalled interface {
	Post(w http.ResponseWriter, r *http.Request)
}

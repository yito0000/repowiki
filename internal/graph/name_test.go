package graph

import "testing"

func TestLastPathElem(t *testing.T) {
	for in, want := range map[string]string{
		"net/http": "http", "github.com/redis/go-redis/v9": "go-redis", "gopkg.in/yaml.v3": "yaml",
		"example.com/probe/v2": "probe", "github.com/jackc/pgx/v5/pgxpool": "pgxpool", "shop": "shop",
	} {
		if got := LastPathElem(in); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

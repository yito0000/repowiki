package sql

import "testing"

func TestIsMySQL(t *testing.T) {
	for src, want := range map[string]bool{
		"CREATE TABLE `t` (id int)":                            true,
		"CREATE TABLE t (id int AUTO_INCREMENT)":               true,
		"CREATE TABLE t (id int) ENGINE=InnoDB":                true,
		"CREATE TABLE t (id int unsigned)":                     true,
		"CREATE TABLE t (id BIGINT(20) UNSIGNED)":              true,
		"CREATE TABLE t (p DECIMAL(10, 2) UNSIGNED)":           true,
		"CREATE TABLE t (s ENUM('a', 'b'))":                    true,
		"CREATE TABLE t (id int COMMENT 'key')":                true,
		"ALTER TABLE t COMMENT = 'x'":                          true,
		"-- `t`\n/* `t` */ CREATE TABLE t (id int)":            false,
		"CREATE TABLE t (a text DEFAULT '`x` AUTO_INCREMENT')": false,
		"DO $$ BEGIN EXECUTE '`'; END $$;":                     false,
		"CREATE TYPE s AS ENUM ('a')":                          false,
		"COMMENT ON TABLE t IS 'x'":                            false,
		"CREATE TABLE t (unsigned int, engine text)":           false,
		"CREATE TABLE t (id int)":                              false,
	} {
		if got := isMySQL([]byte(src)); got != want {
			t.Errorf("isMySQL(%q) = %v", src, got)
		}
	}
}

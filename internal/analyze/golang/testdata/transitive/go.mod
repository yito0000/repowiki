module example.com/transitive

go 1.22

require github.com/example/lib v1.2.0

replace github.com/example/lib => ../stubs/lib

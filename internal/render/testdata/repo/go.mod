module example.com/mod

go 1.26.0

require example.com/mod/tools v0.0.0

require golang.org/x/mod v0.42.0 // indirect

replace example.com/mod/tools => ./tools

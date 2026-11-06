module example.com/entry

go 1.22

require (
	github.com/example/lib v1.2.0
	github.com/go-chi/chi/v5 v5.0.0
	github.com/gorilla/mux v1.8.0
	github.com/spf13/cobra v1.8.0
	github.com/spf13/pflag v1.0.0
	github.com/spf13/viper v1.18.0
)

replace (
	github.com/example/lib => ../stubs/lib
	github.com/go-chi/chi/v5 => ../stubs/chi
	github.com/gorilla/mux => ../stubs/mux
	github.com/spf13/cobra => ../stubs/cobra
	github.com/spf13/pflag => ../stubs/pflag
	github.com/spf13/viper => ../stubs/viper
)

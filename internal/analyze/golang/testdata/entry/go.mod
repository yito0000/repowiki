module example.com/entry

go 1.22

require (
	github.com/example/lib v1.2.0
	github.com/gin-gonic/gin v1.10.1
	github.com/go-chi/chi/v5 v5.0.0
	github.com/gorilla/mux v1.8.0
	github.com/labstack/echo/v4 v4.15.1
	github.com/labstack/echo/v5 v5.4.2
	github.com/spf13/cobra v1.8.0
	github.com/spf13/pflag v1.0.0
	github.com/spf13/viper v1.18.0
)

replace (
	github.com/example/lib => ../stubs/lib
	github.com/gin-gonic/gin => ../stubs/gin
	github.com/go-chi/chi/v5 => ../stubs/chi
	github.com/gorilla/mux => ../stubs/mux
	github.com/labstack/echo/v4 => ../stubs/echo4
	github.com/labstack/echo/v5 => ../stubs/echo5
	github.com/spf13/cobra => ../stubs/cobra
	github.com/spf13/pflag => ../stubs/pflag
	github.com/spf13/viper => ../stubs/viper
)

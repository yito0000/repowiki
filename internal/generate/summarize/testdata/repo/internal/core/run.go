package core

// Run runs with the options.
func Run(o Options) error {
	if o.Verbose {
		println("verbose")
	}
	return nil
}

package main

import "os"

// newExecute runs the root command and returns the process exit code.
func run() int {
	if err := newRootCmd().Execute(); err != nil {
		os.Stderr.WriteString("veil: " + err.Error() + "\n")
		return 1
	}
	return 0
}

func main() {
	os.Exit(run())
}

package buildinfo

import "os"

// Version is set at link time via -ldflags; defaults to "dev" for local runs.
var Version = "dev"

func Current() string {
	if value := os.Getenv("APP_VERSION"); value != "" {
		return value
	}
	return Version
}
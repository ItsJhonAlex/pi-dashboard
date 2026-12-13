package buildinfo

import "testing"

func TestCurrentPrefersAppVersionEnv(t *testing.T) {
	previous := Version
	t.Cleanup(func() { Version = previous })

	Version = "embedded"
	t.Setenv("APP_VERSION", "from-env")

	if got := Current(); got != "from-env" {
		t.Fatalf("Current() = %q, want from-env", got)
	}
}
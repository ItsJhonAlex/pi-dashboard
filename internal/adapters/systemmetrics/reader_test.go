package systemmetrics

import (
	"runtime"
	"testing"
)

func TestSystemDiskPathUsesHostRootWhenSet(t *testing.T) {
	t.Setenv("HOST_ROOT", "/host")
	got := systemDiskPath()
	if got != "/host" {
		t.Fatalf("systemDiskPath() = %q, want /host", got)
	}
}

func TestSystemDiskPathFallsBackWithoutHostRoot(t *testing.T) {
	t.Setenv("HOST_ROOT", "")
	got := systemDiskPath()
	if runtime.GOOS == "windows" {
		if got == "" {
			t.Fatal("expected non-empty Windows disk path")
		}
		return
	}
	if got != "/" {
		t.Fatalf("systemDiskPath() = %q, want /", got)
	}
}

func TestSystemDiskPathTrimsTrailingSlashExceptRoot(t *testing.T) {
	t.Setenv("HOST_ROOT", "/host/")
	got := systemDiskPath()
	if got != "/host" {
		t.Fatalf("systemDiskPath() = %q, want /host", got)
	}
}

package httpadapter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pi-dashboard/internal/buildinfo"
)

func TestVersionHandlerReturnsCurrentBuildInfo(t *testing.T) {
	previous := buildinfo.Version
	t.Cleanup(func() { buildinfo.Version = previous })

	buildinfo.Version = "abc1234"

	response := httptest.NewRecorder()
	versionHandler(response, httptest.NewRequest(http.MethodGet, "/api/version", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if cache := response.Header().Get("Cache-Control"); cache != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cache)
	}
	if !strings.Contains(response.Body.String(), `"version":"abc1234"`) {
		t.Fatalf("body = %s", response.Body.String())
	}
}
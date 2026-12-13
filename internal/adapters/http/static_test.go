package httpadapter

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pi-dashboard/internal/application/usecase"
)

func TestSpaFileServerServesIndexAndAssets(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "<html>ok</html>")
	writeFile(t, filepath.Join(dir, "assets", "app.js"), "console.log(1)")

	handler := spaFileServer(dir)

	indexResp := httptest.NewRecorder()
	handler.ServeHTTP(indexResp, httptest.NewRequest(http.MethodGet, "/", nil))
	if indexResp.Code != http.StatusOK {
		t.Fatalf("GET / status = %d", indexResp.Code)
	}
	if !strings.Contains(indexResp.Body.String(), "<html>ok</html>") {
		t.Fatalf("unexpected index body: %s", indexResp.Body.String())
	}

	assetResp := httptest.NewRecorder()
	handler.ServeHTTP(assetResp, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if assetResp.Code != http.StatusOK {
		t.Fatalf("GET /assets/app.js status = %d", assetResp.Code)
	}

	spaResp := httptest.NewRecorder()
	handler.ServeHTTP(spaResp, httptest.NewRequest(http.MethodGet, "/containers", nil))
	if spaResp.Code != http.StatusOK {
		t.Fatalf("GET /containers status = %d", spaResp.Code)
	}
	if !strings.Contains(spaResp.Body.String(), "<html>ok</html>") {
		t.Fatalf("SPA fallback missing index content")
	}
}

func TestRouterKeepsAPIAndServesSpa(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "<html>dashboard</html>")

	list := usecase.NewListContainers(stubContainerReader{})
	metrics := usecase.NewGetHostMetrics(stubHostMetricsReader{})
	router := NewRouter(list, metrics, dir)

	health := httptest.NewRecorder()
	router.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("GET /api/health status = %d body=%s", health.Code, health.Body.String())
	}
	if !strings.Contains(health.Body.String(), `"status"`) {
		t.Fatalf("health body = %s", health.Body.String())
	}

	home := httptest.NewRecorder()
	router.ServeHTTP(home, httptest.NewRequest(http.MethodGet, "/", nil))
	if home.Code != http.StatusOK {
		t.Fatalf("GET / status = %d", home.Code)
	}
	if !strings.Contains(home.Body.String(), "dashboard") {
		t.Fatalf("home body = %s", home.Body.String())
	}
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

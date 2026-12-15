package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testRoot() fstest.MapFS {
	return fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><title>Open Thread</title>")},
		"assets/index-1.js": {Data: []byte("console.log('open thread')")},
		"favicon.svg":       {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>")},
	}
}

func TestHandlerServesClientRoutes(t *testing.T) {
	handler := Handler(testRoot())

	for _, target := range []string{"/", "/t/12", "/?view=yours"} {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d", target, recorder.Code)
		}
		if contentType := recorder.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
			t.Fatalf("%s content type = %q", target, contentType)
		}
		if !strings.Contains(recorder.Body.String(), "Open Thread") {
			t.Fatalf("%s did not serve index.html", target)
		}
	}
}

func TestHandlerServesAssetsWithLongCache(t *testing.T) {
	handler := Handler(testRoot())

	request := httptest.NewRequest(http.MethodGet, "/assets/index-1.js", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("asset returned %d", recorder.Code)
	}
	if cache := recorder.Header().Get("Cache-Control"); cache != "public, max-age=31536000, immutable" {
		t.Fatalf("asset cache control = %q", cache)
	}
	if body, _ := io.ReadAll(recorder.Result().Body); !strings.Contains(string(body), "open thread") {
		t.Fatal("asset body was not served")
	}
}

func TestHandlerDoesNotFallBackForMissingFiles(t *testing.T) {
	handler := Handler(testRoot())

	request := httptest.NewRequest(http.MethodGet, "/missing.js", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing file returned %d", recorder.Code)
	}
}

func TestHandlerReportsMissingBuild(t *testing.T) {
	handler := Handler(fstest.MapFS{})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("empty build returned %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "make build") {
		t.Fatalf("empty build body = %q", recorder.Body.String())
	}
}

func TestHandlerRejectsWrites(t *testing.T) {
	handler := Handler(testRoot())

	request := httptest.NewRequest(http.MethodPost, "/t/1", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST returned %d", recorder.Code)
	}
	if allow := recorder.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Fatalf("Allow header = %q", allow)
	}
}

func TestHandlerKeepsPathsInsideTheBundle(t *testing.T) {
	handler := Handler(testRoot())

	request := httptest.NewRequest(http.MethodGet, "/../index.html", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "Open Thread") {
		t.Fatalf("escaped path returned %d", recorder.Code)
	}
}

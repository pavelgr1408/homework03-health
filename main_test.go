package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	for _, path := range []string{"/health", "/health/"} {
		response := httptest.NewRecorder()
		routes().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 200 || strings.TrimSpace(response.Body.String()) != `{"status":"OK"}` || response.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s: %d %s", path, response.Code, response.Body.String())
		}
	}
}

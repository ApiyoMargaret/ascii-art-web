package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func init() {
	// This moves the "Working Directory" up one level to the project root
	// so the code can find the /templates and /banners folders.
	err := os.Chdir("..")
	if err != nil {
		panic("Could not change directory to root: " + err.Error())
	}
}

// TestHome checks the GET / route
func TestHome(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{"Valid path", "/", http.StatusOK},
		{"Invalid path", "/something-else", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(Home)

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Home handler returned wrong status code: got %v want %v", rr.Code, tt.expectedStatus)
			}
		})
	}
}

// TestAsciiArt checks the POST /ascii-art route
func TestAsciiArt(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		formText       string
		formBanner     string
		expectedStatus int
	}{
		{"Valid request", "POST", "Hello", "standard", http.StatusOK},
		{"Invalid method", "Get", "Hello", "standard", http.StatusBadRequest},
		{"Invalid banner", "POST", "Hello", "matrix", http.StatusBadRequest},
		{"Empty text", "POST", "", "standard", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// create for data
			form := url.Values{}
			form.Add("text", tt.formText)
			form.Add("banner", tt.formBanner)

			req, err := http.NewRequest(tt.method, "/ascii-art", strings.NewReader(form.Encode()))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Add("Content-Type", "application/x-www-form-urlencode")

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(AsciiArt)

			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %v, got %v", tt.name, tt.expectedStatus, rr.Code)
			}
		})
	}
}

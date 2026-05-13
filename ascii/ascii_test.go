package ascii

import (
	"strings"
	"testing"
	"os"
)

func init() {
		// Temporarily steps out to the root folder during testing
		// so the path "ascii/banners/..." resolves correctly
		_= os.Chdir("../")
}

func TestGenerateASCII(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		bannerName   string
		wantContains string
	}{
		{
			name:         "Test Standard A",
			input:        "A",
			bannerName:   "standard",
			wantContains: "/\\",
		},
		{
			name:         "Test Shadow A",
			input:        "A",
			bannerName:   "shadow",
			wantContains: "_|_|",
		},
		{
			name:         "Empty Input",
			input:        "",
			bannerName:   "standard",
			wantContains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Pass ONLY "../" + name. 
			// Your function adds "banners/" and ".txt" automatically.
			got, err := GenerateASCII(tt.input, tt.bannerName)

			if err != nil {
				t.Fatalf("GenerateASCII() returned unexpected error: %v", err)
			}

			if !strings.Contains(got, tt.wantContains) {
				t.Errorf("GenerateASCII() = %q, want it to contain %q", got, tt.wantContains)
			}
		})
	} 
} // <--- This closes TestGenerateASCII

func TestLoadBanner_Error(t *testing.T) {
	_, err := LoadBanner("non_existent_file.txt")
	if err == nil {
		t.Error("Expected an error for a missing file, but got nil")
	}
}

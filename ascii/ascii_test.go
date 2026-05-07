package ascii

import (
	"testing"
)

func TestGenerateASCII(t *testing.T) {
	// 1. Setup a "mock" banner for testing
	// We only define 'A' and 'B' to keep it simple.
	mockBanner := map[rune][]string{
		'A': {" A ", "A A", "AAA", "A A", "A A", "A A", "A A", "A A"},
		'B': {"BB ", "B B", "BB ", "B B", "B B", "B B", "B B", "BB "},
	}

	// 2. Define test cases
	tests := []struct {
		name  string
		input string
		want  string // The expected output string
	}{
		{
			name:  "Simple string",
			input: "AB",
			// We expect the first row of A + first row of B, then second rows, etc.
			want: " A BB \nA AB B\nAAA BB \nA AB B\nA AB B\nA AB B\nA AB B\nA AB B\n",
		},
		{
			name:  "Empty line (newline)",
			input: "",
			want:  "\n",
		},
	}

	// 3. Run the tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateASCII(tt.input, mockBanner)
			if got != tt.want {
				t.Errorf("GenerateASCII() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadBanner_Error(t *testing.T) {
	// Test how the code handles a missing file
	_, err := LoadBanner("non_existent_file.txt")
	if err == nil {
		t.Error("Expected an error when loading a non-existent file, but got nil")
	}
}

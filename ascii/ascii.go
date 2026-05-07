package ascii

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Check user input
	if len(os.Args) < 2 {
		fmt.Print("usage: go run . \"your text\"")
		return
	}

	// user input
	input := os.Args[1]
	input = strings.ReplaceAll(input, "\\n", "\n") // Note the double backslash to find the literal \n

	// 2. Load ASCII banner file
	banner, err := LoadBanner("banner/standard.txt")
	if err != nil {
		fmt.Print("Error loading banner:", err)
		return
	}

	// 3. Generate ASCII art
	result := GenerateASCII(input, banner)

	// 4. Print result
	fmt.Print(result)
}

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	banner := make(map[rune][]string)

	char := rune(32) // ASCII space starts at 32

	for i := 1; i < len(lines); i += 9 {
		if i+8 > len(lines) {
			break
		}
		banner[char] = lines[i : i+8]
		char++
	}

	return banner, nil
}

func GenerateASCII(input string, banner map[rune][]string) string {
	var result strings.Builder

	lines := strings.Split(input, "\n")

    for _, line := range lines {
        if line == "" {
            result.WriteString("\n")
            continue
        }

        // Print the 8 rows of ASCII
        for row := 0; row < 8; row++ {
            for _, ch := range line {
                if charLines, ok := banner[ch]; ok {
                    result.WriteString(charLines[row])
                }
            }
            result.WriteString("\n")
        }
    }
    return result.String()
}

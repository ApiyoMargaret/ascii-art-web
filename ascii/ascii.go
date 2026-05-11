package ascii

import (
	"os"
	"strings"
)


func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// Standardize line endings to Unix style (\n)
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")
	
	banner := make(map[rune][]string)
	char := rune(32)

	for i := 1; i < len(lines); i += 9 {
		if i+8 > len(lines) {
			break
		}
		banner[char] = lines[i : i+8]
		char++
	}

	return banner, nil
}

// Change the signature to take a string and return (string, error)
func GenerateASCII(input string, bannerName string) (string, error) {
	// 1. Load the banner map based on the name provided
	filePath := "banner/" + bannerName + ".txt"
	banner, err := LoadBanner(filePath)
	if err != nil {
		return "", err
	}

	var result strings.Builder
	lines := strings.Split(input, "\n")

	for _, line := range lines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		for row := 0; row < 8; row++ {
			for _, ch := range line {
				if charLines, ok := banner[ch]; ok {
					result.WriteString(charLines[row])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}

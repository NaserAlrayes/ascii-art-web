package functions

import (
	"fmt"
	"os"
	"strings"
)

const (
	charHeight = 8
	blockSize = charHeight + 1
	firstChar = ' '
	lastChar = '~'
	expectedLines = (lastChar - firstChar + 1) * blockSize
)

func loadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading banner %q: %w", path, err)
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	if len(lines) < expectedLines {
		return nil, fmt.Errorf("banner %q is malformed: got %d lines, want at least %d",
			path, len(lines), expectedLines)
	}
	return lines, nil
}

func artLine(lines []string, r rune, row int) (string, error) {
	if r < firstChar || r > lastChar {
		return "", fmt.Errorf("unsupported character %q", r)
	}
	index := int(r-firstChar)*blockSize + 1 + row
	return lines[index], nil
}

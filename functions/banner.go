package functions

import (
	"fmt"
	"os"
	"strings"
)

const (
	// charHeight is the number of lines each character occupies in a banner file.
	charHeight = 8
	// blockSize is charHeight plus the blank separator line that follows it.
	blockSize = charHeight + 1
	// firstChar is the first printable ASCII character, which the banner starts with.
	firstChar = ' '
	// lastChar is the last printable ASCII character in a banner file.
	lastChar = '~'
	// expectedLines is the minimum line count of a well-formed banner file.
	expectedLines = (lastChar - firstChar + 1) * blockSize
)

// loadBanner reads a banner file and returns it split into lines.
// Line 0 is the leading blank line; the art for ' ' begins at line 1.
func loadBanner(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading banner %q: %w", path, err)
	}

	// Normalise Windows line endings so the trailing \r does not become
	// part of the art and shift every column to the right.
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	if len(lines) < expectedLines {
		return nil, fmt.Errorf("banner %q is malformed: got %d lines, want at least %d",
			path, len(lines), expectedLines)
	}
	return lines, nil
}

// artLine returns row (0-7) of the art for character r.
// Characters sit in ASCII order, so subtracting firstChar converts the
// character's code into its position in the file.
func artLine(lines []string, r rune, row int) (string, error) {
	if r < firstChar || r > lastChar {
		return "", fmt.Errorf("unsupported character %q", r)
	}
	index := int(r-firstChar)*blockSize + 1 + row
	return lines[index], nil
}

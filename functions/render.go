package functions

import "strings"

const newline = "\n"

func Render(input string, lines []string) (string, error) {
	segments := strings.Split(input, newline)
	blocks := make([]string, 0, len(segments))
	drewArt := false

	for _, segment := range segments {
		block, err := renderSegment(segment, lines)
		if err != nil {
			return "", err
		}
		if block != "" {
			drewArt = true
		}
		blocks = append(blocks, block)
	}

	out := strings.Join(blocks, "\n")
	if !drewArt {
		return out, nil
	}
	return out + "\n", nil
}

func renderSegment(segment string, lines []string) (string, error) {
	if segment == "" {
		return "", nil
	}

	rows := make([]string, 0, charHeight)
	for row := 0; row < charHeight; row++ {
		var sb strings.Builder
		for _, r := range segment {
			art, err := artLine(lines, r, row)
			if err != nil {
				return "", err
			}
			sb.WriteString(art)
		}
		rows = append(rows, sb.String())
	}
	return strings.Join(rows, "\n"), nil
}

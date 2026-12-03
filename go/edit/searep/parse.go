package searep

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Parse parses a response string into substitutions.
// Empty lines and unexpected content between blocks are ignored with a warning to stderr.
// A missing closing fence is tolerated with a warning to stderr.
// This is very procedural but splitting it would make it harder to follow.
//
//revive:disable:cognitive-complexity,cyclomatic,function-length
func Parse(response string) ([]Block, error) {
	lines := strings.Split(response, "\n")
	var result []Block

	for i := 0; i < len(lines); {
		// Skip empty lines.
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		if i == len(lines) {
			break
		}

		// Allow arbitrary content between blocks but warn about it.
		// Only a file path followed by an opening fence and a search marker starts a block.
		if !isBlockStart(lines, i) {
			msg := "warning: ignoring unexpected content on line %d: %q\n"
			fmt.Fprintf(os.Stderr, msg, i+1, lines[i])
			i++
			continue
		}

		// File path.
		file := lines[i]
		if !isValidPath(file) {
			return nil, fmt.Errorf("invalid substitution file path on line %d", i+1)
		}
		i++

		// Code block fence.
		if i >= len(lines) || !strings.HasPrefix(lines[i], "```") {
			return nil, fmt.Errorf("expected opening code fence after file path %q", file)
		}
		i++
		if i >= len(lines) || lines[i] != SearchMarker {
			return nil, fmt.Errorf("expected search marker for %q", file)
		}
		i++

		// Seek separator.
		searchLines, next, ok := collectUntil(lines, i, SeparatorMarker)
		if !ok {
			return nil, fmt.Errorf("missing separator marker for %q", file)
		}
		i = next + 1

		// Seek end of replacement section.
		replaceLines, next, ok := collectUntil(lines, i, ReplaceMarker)
		if !ok {
			return nil, fmt.Errorf("missing replacement marker for %q", file)
		}
		i = next + 1

		// Shitty models tend to forget the last closing block fence so parsing is lenient, warn and
		// continue if missing.
		if i >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
			fmt.Fprintf(os.Stderr, "warning: expected closing code fence for %q\n", file)
			for i < len(lines) && strings.TrimSpace(lines[i]) == "" { // Skip empty lines.
				i++
			}
			if i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				i++
			}
			// If still not found, just continue to the next iteration.
		} else {
			i++
		}

		result = append(result, Block{
			Filepath: file,
			Search:   joinBlockLines(searchLines),
			Replace:  joinBlockLines(replaceLines),
		})
	}

	if len(result) == 0 {
		return nil, errors.New("response contains no complete search/replace blocks")
	}

	return result, nil
}

func isValidPath(file string) bool {
	return file != "" && strings.TrimSpace(file) == file &&
		file != SearchMarker && file != SeparatorMarker && file != ReplaceMarker
}

// isBlockStart reports whether lines[i] starts a search/replace block:
// a file path followed by an opening code fence and a search marker.
func isBlockStart(lines []string, i int) bool {
	if i+2 >= len(lines) {
		return false
	}
	if !isValidPath(lines[i]) {
		return false
	}
	if !strings.HasPrefix(lines[i+1], "```") {
		return false
	}
	return lines[i+2] == SearchMarker
}

// collectUntil collects lines from start until the marker line.
// Returns the collected lines (without the marker), the index of the marker, and whether the marker
// was found.
func collectUntil(lines []string, start int, marker string) ([]string, int, bool) {
	for i := start; i < len(lines); i++ {
		if lines[i] == marker {
			return lines[start:i], i, true
		}
	}
	return nil, 0, false
}

func joinBlockLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

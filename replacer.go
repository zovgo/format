package format

import (
	"fmt"
	"strings"
)

// Replacer handles placeholder replacement in strings. It is alternative to
// strings.Replacer, but for the Formatter.
type Replacer struct {
	buf strings.Builder
}

// replace performs placeholder replacement in the template using values from pairs.
func (replacer *Replacer) replace(template string, pairs []string) string {
	if len(pairs) == 0 {
		return template
	}
	replacer.prepareBuffer(template)
	replacer.processTemplate(template, pairs)
	return replacer.buf.String()
}

// prepareBuffer initializes the buffer with extra capacity for replacements.
func (replacer *Replacer) prepareBuffer(template string) {
	replacer.buf.Reset()
	replacer.buf.Grow(len(template) + 200) // Extra capacity for replacements
}

// processTemplate processes the template, replacing placeholders with its pair
// values.
func (replacer *Replacer) processTemplate(template string, pairs []string) {
	start := 0

	for i := 0; i < len(template); i++ {
		if replacer.isStartOfKey(template, i) {
			if end := replacer.findKeyEnd(template, i); end != -1 {
				replacer.appendTextSegment(template, start, i)
				replacer.replaceOrKeepKey(template, i, end, pairs)
				start = end + 1
				i = end // skip to the end of the key
			}
		}
	}
	replacer.appendTextSegment(template, start, len(template))
}

// isStartOfKey checks if the current position is the start of a placeholder.
func (replacer *Replacer) isStartOfKey(template string, pos int) bool {
	return template[pos] == '[' && pos+1 < len(template)
}

// findKeyEnd finds the end of a placeholder starting from the given position.
// Returns -1 if the closing bracket is not found.
func (replacer *Replacer) findKeyEnd(template string, start int) int {
	for j := start + 1; j < len(template); j++ {
		if template[j] == ']' {
			for k := start + 1; k < j; k++ {
				if template[k] == '[' || template[k] == ']' {
					return -1
				}
			}
			return j
		}
	}
	return -1
}

// appendTextSegment appends a text segment to the buffer.
func (replacer *Replacer) appendTextSegment(template string, start, end int) {
	if start < end {
		replacer.buf.WriteString(template[start:end])
	}
}

// replaceOrKeepKey replaces a placeholder with the pair value or keeps the
// original.
func (replacer *Replacer) replaceOrKeepKey(template string, start, end int, pairs []string) {
	key := template[start+1 : end]
	fullKey := "[" + key + "]"
	for k := 0; k < len(pairs); k += 2 {
		if pairs[k] == fullKey {
			replacer.buf.WriteString(pairs[k+1])
			return
		}
	}
	replacer.buf.WriteString(template[start : end+1])
}

func format(a []any) string {
	return strings.TrimSuffix(fmt.Sprintln(a...), "\n")
}

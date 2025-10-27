// Package format is lightweight implementation of the formatting messages. Its
// logic may be similar to the classical strings.Replacer.
// The formatter uses its own Replacer implementation, that makes it very
// lightweight.
// It also builds the string only ONCE, to prevent re-allocations. However, you
// can reset the formatter via Reset or ResetWithSource methods.
//
// Usage examples:
//
//	formatter := format.F("some string with [SOME_KEY]").With("SOME_KEY", "some value")
//	str := formatter.F() // or formatter.String()
//
//	// or
//
//	str := format.F("some string with [SOME_KEY]").WithFinal("SOME_KEY", "some value")
package format

import (
	"fmt"
	"sync"
)

// Formatter is the main implementation of formatter.
// You can read more about it in the package documentation.
type Formatter struct {
	source   string
	pairs    []string
	replacer *Replacer
	build    *sync.Once
	built    string
}

// F creates new Formatter with optional source string.
func F(v ...any) *Formatter {
	var source string
	if len(v) > 0 {
		source = format(v)
	}
	return &Formatter{
		source:   source,
		build:    new(sync.Once),
		replacer: new(Replacer),
	}
}

// With appends key-value pair to the formatter.
func (formatter *Formatter) With(key string, value any) *Formatter {
	if formatter.built != "" {
		// Don't add any pairs.
		return formatter
	}
	formatter.pairs = append(formatter.pairs, "["+key+"]", fmt.Sprint(value))
	return formatter
}

// WithSource updates the formatter source string.
// Does nothing if formatter has already been built.
func (formatter *Formatter) WithSource(source string) *Formatter {
	if formatter.built != "" {
		return formatter
	}
	formatter.source = source
	return formatter
}

// WithFinal is alias to With, but that instantly returns output of F.
func (formatter *Formatter) WithFinal(key string, value any) string {
	formatter.With(key, value)
	return formatter.F()
}

// F formats the string.
func (formatter *Formatter) F() (result string) {
	if formatter.built != "" {
		return formatter.built
	}
	formatter.build.Do(formatter.doBuild(&result))
	return
}

func (formatter *Formatter) doBuild(src *string) func() {
	return func() {
		if len(formatter.pairs) == 0 {
			*src = formatter.source
			return
		}
		if (len(formatter.pairs) % 2) != 0 {
			// Not even
			formatter.pairs = append(formatter.pairs, "BADKEY")
		}
		formatter.built = formatter.replacer.replace(formatter.source, formatter.pairs)
		*src = formatter.built
	}
}

// String implements fmt.Stringer and is an alias to F.
func (formatter *Formatter) String() string {
	return formatter.F()
}

// Reset resets all formatter key-value pairs, but saves its capacity.
func (formatter *Formatter) Reset() *Formatter {
	// Clear the pairs without resetting capacity
	formatter.pairs = formatter.pairs[:0]
	formatter.built = ""
	formatter.build = new(sync.Once)
	return formatter
}

// ResetWithSource is an alias to Reset, that is also updating the source
// string.
func (formatter *Formatter) ResetWithSource(src string) *Formatter {
	formatter.source = src
	formatter.Reset()
	return formatter
}

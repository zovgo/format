package format_test

import (
	"fmt"
	"github.com/go-playground/assert/v2"
	"github.com/zovgo/format"
	"testing"
)

const (
	name = "john"
	mode = "death run"
)

func TestFormatWork(t *testing.T) {
	formatter := func(source string) *format.Formatter {
		return format.F(source).
			With("NAME", name).
			With("MODE_NAME", mode)
	}
	t.Run("full example", func(t *testing.T) {
		source := "[NAME] just joined to [MODE_NAME]"
		expected := f("%s just joined to %s", name, mode)

		result := formatter(source).F()
		assert.Equal(t, expected, result)
	})
	t.Run("not full source", func(t *testing.T) {
		for expected, source := range map[string]string{
			f("%s joined to some mode", name): "[NAME] joined to some mode",
			f("Someone joined to %s", mode):   "Someone joined to [MODE_NAME]",
			"Someone joined to some mode":     "Someone joined to some mode",
		} {
			result := formatter(source).F()
			assert.Equal(t, expected, result)
		}
	})
	t.Run("multiple brackets", func(t *testing.T) {
		source := "[[NAME]]] just [][[[]]] joined to [[[[MODE_NAME]]]"
		expected := f("[%s]] just [][[[]]] joined to [[[%s]]", name, mode)

		result := formatter(source).F()
		assert.Equal(t, expected, result)
	})
	t.Run("empty string", func(t *testing.T) {
		result := format.F("").F()
		expected := ""
		assert.Equal(t, expected, result)
	})
	t.Run("empty string with brackets", func(t *testing.T) {
		source := "[[[EMPTY]]]"
		expected := "[[]]"
		result := format.F(source).WithFinal("EMPTY", "")
		assert.Equal(t, expected, result)
	})
}

func BenchmarkFormatterPerformance(b *testing.B) {
	result := format.F("user [NAME] did some [ACTION] while another [ANOTHER_NAME] is doing some [ANOTHER_ACTION] at the same time").
		With("NAME", "billy").
		With("ACTION", "shit").
		With("ANOTHER_NAME", "michael jackson").
		With("ANOTHER_ACTION", "injecting propofol into his veins")

	for b.Loop() {
		_ = result.F() // Will be called once
	}
	b.ReportAllocs()
}

func BenchmarkFormatterPerformance2(b *testing.B) {
	result := func() *format.Formatter {
		return format.F("user [NAME] did some [ACTION] while another [ANOTHER_NAME] is doing some [ANOTHER_ACTION] at the same time").
			With("NAME", "billy").
			With("ACTION", "shit").
			With("ANOTHER_NAME", "michael jackson").
			With("ANOTHER_ACTION", "injecting propofol into his veins")
	}
	for b.Loop() {
		_ = result().F()
	}
	b.ReportAllocs()
}

func TestFormatType(t *testing.T) {
	for _, tt := range []struct {
		name     string
		value    any
		expected string
	}{
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"float", 3.14, "3.14"},
		{"bool", true, "true"},
		{"nil", nil, "<nil>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := format.F("[VALUE]").WithFinal("VALUE", tt.value)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func f(s string, a ...any) string {
	return fmt.Sprintf(s, a...)
}

package format_test

import (
	"github.com/zovgo/format"
	"strings"
	"testing"
)

const template = "user [NAME] did some [ACTION] while another [ANOTHER_NAME] is doing some [ANOTHER_ACTION] at the same time"

func BenchmarkFormatterReplacer(b *testing.B) {
	formatter := format.F(template).
		With("NAME", "billy").
		With("ACTION", "shit").
		With("ANOTHER_NAME", "michael jackson").
		With("[ANOTHER_ACTION]", "injecting propofol into his veins")
	for b.Loop() {
		_ = formatter.F()
	}
	b.ReportAllocs()
}

func BenchmarkFormatterReplacer2(b *testing.B) {
	formatter := func() *format.Formatter {
		return format.F(template).
			With("NAME", "billy").
			With("ACTION", "shit").
			With("ANOTHER_NAME", "michael jackson").
			With("[ANOTHER_ACTION]", "injecting propofol into his veins")
	}
	for b.Loop() {
		_ = formatter().F()
	}
	b.ReportAllocs()
}

func BenchmarkStringsReplacer(b *testing.B) {
	replacer := strings.NewReplacer(
		"[NAME]", "billy",
		"[ACTION]", "shit",
		"[ANOTHER_NAME]", "michael jackson",
		"[ANOTHER_ACTION]", "injecting propofol into his veins",
	)
	for b.Loop() {
		_ = replacer.Replace(template)
	}
	b.ReportAllocs()
}

func BenchmarkStringsReplacer2(b *testing.B) {
	replacer := func() *strings.Replacer {
		return strings.NewReplacer(
			"[NAME]", "billy",
			"[ACTION]", "shit",
			"[ANOTHER_NAME]", "michael jackson",
			"[ANOTHER_ACTION]", "injecting propofol into his veins",
		)
	}
	for b.Loop() {
		_ = replacer().Replace(template)
	}
	b.ReportAllocs()
}

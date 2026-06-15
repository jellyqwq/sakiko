package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDisplayWidth(t *testing.T) {
	tests := map[string]int{
		"AAPL":       4,
		"苹果":         4,
		"恒生互联网ETF华安": 17,
		"0.8890 CNY": 10,
	}

	for input, want := range tests {
		if got := displayWidth(input); got != want {
			t.Fatalf("displayWidth(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestPrintAlignedTableAlignsWideNames(t *testing.T) {
	columns := []struct {
		title string
		align columnAlign
	}{
		{"NAME", alignLeft},
		{"PRICE", alignRight},
		{"ALERT", alignLeft},
	}
	rows := [][]string{
		{"苹果", "287.51 USD", "-"},
		{"恒生互联网ETF华安", "0.8890 CNY", "-"},
		{"-", "x", "quote unavailable"},
	}

	var out bytes.Buffer
	printAlignedTable(&out, columns, rows)
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4:\n%s", len(lines), out.String())
	}

	priceCells := []string{"PRICE", "287.51 USD", "0.8890 CNY", "x"}
	priceRightEdges := make(map[int]bool)
	for i, line := range lines {
		start := visibleIndex(line, priceCells[i])
		if start < 0 {
			t.Fatalf("could not find %q in line %q", priceCells[i], line)
		}
		priceRightEdges[start+displayWidth(priceCells[i])] = true
	}
	if len(priceRightEdges) != 1 {
		t.Fatalf("price column is not right-aligned; edges=%v\n%s", priceRightEdges, out.String())
	}
}

func visibleIndex(s, needle string) int {
	byteIndex := strings.Index(s, needle)
	if byteIndex < 0 {
		return -1
	}
	return displayWidth(s[:byteIndex])
}

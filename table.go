package main

import (
	"fmt"
	"io"
	"math"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

type columnAlign int

const (
	alignLeft columnAlign = iota
	alignRight
)

var quoteTableColumns = []struct {
	title string
	align columnAlign
}{
	{"SYMBOL", alignLeft},
	{"NAME", alignLeft},
	{"PRICE", alignRight},
	{"CHANGE", alignRight},
	{"CHANGE%", alignRight},
	{"VOLUME", alignRight},
	{"ALERT", alignLeft},
}

func PrintQuoteTable(w io.Writer, items []WatchItem, quotes map[string]Quote) {
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		quote, ok := quotes[item.Symbol]
		if !ok || quote.Price == 0 {
			name := item.Name
			if name == "" {
				name = "-"
			}
			rows = append(rows, []string{DisplaySymbol(item.Symbol), name, "-", "-", "-", "-", "quote unavailable"})
			continue
		}

		name := item.Name
		if name == "" {
			name = quote.Name
		}
		if name == "" {
			name = "-"
		}

		rows = append(rows, []string{
			DisplaySymbol(item.Symbol),
			name,
			formatPrice(quote.Price) + " " + quote.Currency,
			formatSigned(quote.Change),
			formatPercent(quote.ChangePercent),
			formatLarge(quote.Volume),
			AlertText(item, quote),
		})
	}
	printAlignedTable(w, quoteTableColumns, rows)
}

func printAlignedTable(w io.Writer, columns []struct {
	title string
	align columnAlign
}, rows [][]string) {
	widths := make([]int, len(columns))
	for i, column := range columns {
		widths[i] = displayWidth(column.title)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i >= len(widths) {
				break
			}
			widths[i] = max(widths[i], displayWidth(cell))
		}
	}

	headers := make([]string, len(columns))
	for i, column := range columns {
		headers[i] = column.title
	}
	printAlignedRow(w, headers, widths, columns)
	for _, row := range rows {
		printAlignedRow(w, row, widths, columns)
	}
}

func printAlignedRow(w io.Writer, row []string, widths []int, columns []struct {
	title string
	align columnAlign
}) {
	for i := range columns {
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		padding := widths[i] - displayWidth(cell)
		if padding < 0 {
			padding = 0
		}
		if i == len(columns)-1 {
			fmt.Fprint(w, cell)
			continue
		}
		if columns[i].align == alignRight {
			fmt.Fprint(w, strings.Repeat(" ", padding), cell)
		} else {
			fmt.Fprint(w, cell, strings.Repeat(" ", padding))
		}
		fmt.Fprint(w, "  ")
	}
	fmt.Fprintln(w)
}

func displayWidth(s string) int {
	total := 0
	for _, r := range s {
		if r == '\t' {
			total += 4
			continue
		}
		if r < 32 || r == 0x7f || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			continue
		}
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			total += 2
		default:
			total++
		}
	}
	return total
}

func HasTriggeredAlert(items []WatchItem, quotes map[string]Quote) bool {
	for _, item := range items {
		quote, ok := quotes[item.Symbol]
		if ok && quote.Price > 0 && AlertText(item, quote) != "" {
			return true
		}
	}
	return false
}

func AlertText(item WatchItem, quote Quote) string {
	var alerts []string
	if item.Below != nil && quote.Price <= *item.Below {
		alerts = append(alerts, fmt.Sprintf("<= %s", formatPrice(*item.Below)))
	}
	if item.Above != nil && quote.Price >= *item.Above {
		alerts = append(alerts, fmt.Sprintf(">= %s", formatPrice(*item.Above)))
	}
	if len(alerts) == 0 {
		return "-"
	}
	if item.Note != "" {
		alerts = append(alerts, item.Note)
	}
	return strings.Join(alerts, " ")
}

func formatPrice(value float64) string {
	if math.Abs(value) >= 100 {
		return fmt.Sprintf("%.2f", value)
	}
	if math.Abs(value) >= 1 {
		return fmt.Sprintf("%.3f", value)
	}
	return fmt.Sprintf("%.4f", value)
}

func formatSigned(value float64) string {
	return fmt.Sprintf("%+.2f", value)
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%+.2f%%", value)
}

func formatLarge(value float64) string {
	abs := math.Abs(value)
	switch {
	case abs >= 1_000_000_000:
		return fmt.Sprintf("%.2fB", value/1_000_000_000)
	case abs >= 1_000_000:
		return fmt.Sprintf("%.2fM", value/1_000_000)
	case abs >= 1_000:
		return fmt.Sprintf("%.2fK", value/1_000)
	default:
		return fmt.Sprintf("%.0f", value)
	}
}

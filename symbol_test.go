package main

import "testing"

func TestNormalizeSymbol(t *testing.T) {
	tests := map[string]string{
		"600519":    "sh600519",
		"600519.SH": "sh600519",
		"000001":    "sz000001",
		"000001.SZ": "sz000001",
		"00700":     "hk00700",
		"0700.HK":   "hk00700",
		"hk700":     "hk00700",
		"AAPL":      "usAAPL",
		"aapl.us":   "usAAPL",
		"usmsft":    "usMSFT",
		"USO":       "usUSO",
	}

	for input, want := range tests {
		got, err := NormalizeSymbol(input)
		if err != nil {
			t.Fatalf("NormalizeSymbol(%q) returned error: %v", input, err)
		}
		if got != want {
			t.Fatalf("NormalizeSymbol(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDisplaySymbol(t *testing.T) {
	tests := map[string]string{
		"sh600519": "600519.SH",
		"sz000001": "000001.SZ",
		"hk00700":  "00700.HK",
		"usAAPL":   "AAPL",
	}

	for input, want := range tests {
		if got := DisplaySymbol(input); got != want {
			t.Fatalf("DisplaySymbol(%q) = %q, want %q", input, got, want)
		}
	}
}

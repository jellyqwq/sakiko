package main

import (
	"testing"
	"time"
)

func TestParseTencentResponse(t *testing.T) {
	data := []byte(`v_s_usAAPL="200~Apple~AAPL.OQ~287.51~3.33~1.17~58336072~16698683885~42227.61724~";`)
	quotes, err := parseTencentResponse(data, []string{"AAPL"}, time.Unix(0, 0))
	if err != nil {
		t.Fatalf("parseTencentResponse: %v", err)
	}

	quote := quotes["usAAPL"]
	if quote.Name != "Apple" {
		t.Fatalf("name = %q", quote.Name)
	}
	if quote.Price != 287.51 {
		t.Fatalf("price = %f", quote.Price)
	}
	if quote.Currency != "USD" {
		t.Fatalf("currency = %q", quote.Currency)
	}
}

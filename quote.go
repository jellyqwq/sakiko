package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const tencentEndpoint = "https://qt.gtimg.cn/q="

type Quote struct {
	Symbol        string
	Name          string
	Price         float64
	Change        float64
	ChangePercent float64
	Volume        float64
	Amount        float64
	Currency      string
	FetchedAt     time.Time
}

type TencentProvider struct {
	Client   *http.Client
	Endpoint string
}

func NewTencentProvider() TencentProvider {
	return TencentProvider{
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
		Endpoint: tencentEndpoint,
	}
}

func (p TencentProvider) Fetch(ctx context.Context, symbols []string) (map[string]Quote, error) {
	if len(symbols) == 0 {
		return map[string]Quote{}, nil
	}
	if p.Client == nil {
		p.Client = &http.Client{Timeout: 10 * time.Second}
	}
	if p.Endpoint == "" {
		p.Endpoint = tencentEndpoint
	}

	query := make([]string, 0, len(symbols))
	for _, symbol := range symbols {
		normalized, err := NormalizeSymbol(symbol)
		if err != nil {
			return nil, err
		}
		query = append(query, "s_"+normalized)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Endpoint+strings.Join(query, ","), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "sakiko/0.1")

	resp, err := p.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("quote server returned %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return parseTencentResponse(data, symbols, time.Now())
}

func parseTencentResponse(data []byte, requested []string, fetchedAt time.Time) (map[string]Quote, error) {
	decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(data)
	if err != nil {
		decoded = data
	}

	quotes := make(map[string]Quote, len(requested))
	for _, statement := range bytes.Split(decoded, []byte(";")) {
		statement = bytes.TrimSpace(statement)
		if len(statement) == 0 {
			continue
		}

		key, body, ok := splitTencentStatement(string(statement))
		if !ok {
			continue
		}

		fields := strings.Split(body, "~")
		if len(fields) < 8 {
			continue
		}
		price, err := strconv.ParseFloat(fields[3], 64)
		if err != nil {
			continue
		}
		change, _ := strconv.ParseFloat(fields[4], 64)
		changePercent, _ := strconv.ParseFloat(fields[5], 64)
		volume, _ := strconv.ParseFloat(fields[6], 64)
		amount, _ := strconv.ParseFloat(fields[7], 64)

		quotes[key] = Quote{
			Symbol:        key,
			Name:          fields[1],
			Price:         price,
			Change:        change,
			ChangePercent: changePercent,
			Volume:        volume,
			Amount:        amount,
			Currency:      CurrencyForSymbol(key),
			FetchedAt:     fetchedAt,
		}
	}

	for _, raw := range requested {
		symbol, err := NormalizeSymbol(raw)
		if err != nil {
			return nil, err
		}
		if _, ok := quotes[symbol]; !ok {
			quotes[symbol] = Quote{Symbol: symbol, Currency: CurrencyForSymbol(symbol), FetchedAt: fetchedAt}
		}
	}

	return quotes, nil
}

func splitTencentStatement(statement string) (string, string, bool) {
	idx := strings.Index(statement, "=\"")
	if idx < 0 || !strings.HasSuffix(statement, "\"") {
		return "", "", false
	}

	key := statement[:idx]
	key = strings.TrimPrefix(key, "v_s_")
	key = strings.TrimPrefix(key, "v_")
	body := strings.TrimSuffix(statement[idx+2:], "\"")
	return key, body, true
}

func parsePositiveFloat(value string) (float64, error) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", value)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("number must be positive")
	}
	return parsed, nil
}

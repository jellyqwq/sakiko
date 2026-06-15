package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	aShareCodePattern = regexp.MustCompile(`^\d{6}$`)
	hkCodePattern     = regexp.MustCompile(`^\d{1,5}$`)
	usCodePattern     = regexp.MustCompile(`^[A-Z][A-Z0-9.-]{0,14}$`)
)

func NormalizeSymbol(input string) (string, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return "", fmt.Errorf("empty symbol")
	}

	compact := strings.ReplaceAll(raw, " ", "")
	upper := strings.ToUpper(compact)
	lower := strings.ToLower(compact)

	if strings.HasPrefix(lower, "sh") && len(compact) == 8 && aShareCodePattern.MatchString(compact[2:]) {
		return "sh" + compact[2:], nil
	}
	if strings.HasPrefix(lower, "sz") && len(compact) == 8 && aShareCodePattern.MatchString(compact[2:]) {
		return "sz" + compact[2:], nil
	}
	if strings.HasPrefix(lower, "hk") && hkCodePattern.MatchString(compact[2:]) {
		return normalizeHK(compact[2:])
	}
	if strings.HasPrefix(compact, "us") && len(compact) > 2 {
		return normalizeUS(compact[2:])
	}

	if symbol, ok := normalizeDottedSymbol(upper); ok {
		return symbol, nil
	}

	if aShareCodePattern.MatchString(compact) {
		switch compact[0] {
		case '5', '6', '9':
			return "sh" + compact, nil
		case '0', '1', '2', '3':
			return "sz" + compact, nil
		default:
			return "", fmt.Errorf("cannot infer A-share exchange for %q; use sh%s or sz%s", input, compact, compact)
		}
	}

	if hkCodePattern.MatchString(compact) {
		return normalizeHK(compact)
	}

	return normalizeUS(upper)
}

func normalizeDottedSymbol(upper string) (string, bool) {
	parts := strings.Split(upper, ".")
	if len(parts) != 2 {
		return "", false
	}

	left, right := parts[0], parts[1]
	switch right {
	case "SH", "SS":
		if aShareCodePattern.MatchString(left) {
			return "sh" + left, true
		}
	case "SZ":
		if aShareCodePattern.MatchString(left) {
			return "sz" + left, true
		}
	case "HK":
		symbol, err := normalizeHK(left)
		return symbol, err == nil
	case "US":
		symbol, err := normalizeUS(left)
		return symbol, err == nil
	}

	switch left {
	case "SH":
		if aShareCodePattern.MatchString(right) {
			return "sh" + right, true
		}
	case "SZ":
		if aShareCodePattern.MatchString(right) {
			return "sz" + right, true
		}
	case "HK":
		symbol, err := normalizeHK(right)
		return symbol, err == nil
	case "US":
		symbol, err := normalizeUS(right)
		return symbol, err == nil
	}

	return "", false
}

func normalizeHK(code string) (string, error) {
	if !hkCodePattern.MatchString(code) {
		return "", fmt.Errorf("invalid Hong Kong symbol %q", code)
	}
	value, err := strconv.Atoi(code)
	if err != nil {
		return "", fmt.Errorf("invalid Hong Kong symbol %q", code)
	}
	return fmt.Sprintf("hk%05d", value), nil
}

func normalizeUS(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !usCodePattern.MatchString(code) {
		return "", fmt.Errorf("invalid US symbol %q", code)
	}
	return "us" + code, nil
}

func DisplaySymbol(symbol string) string {
	switch {
	case strings.HasPrefix(symbol, "sh"):
		return symbol[2:] + ".SH"
	case strings.HasPrefix(symbol, "sz"):
		return symbol[2:] + ".SZ"
	case strings.HasPrefix(symbol, "hk"):
		return symbol[2:] + ".HK"
	case strings.HasPrefix(symbol, "us"):
		return strings.ToUpper(symbol[2:])
	default:
		return symbol
	}
}

func CurrencyForSymbol(symbol string) string {
	switch {
	case strings.HasPrefix(symbol, "hk"):
		return "HKD"
	case strings.HasPrefix(symbol, "us"):
		return "USD"
	default:
		return "CNY"
	}
}

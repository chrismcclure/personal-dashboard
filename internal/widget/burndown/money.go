package burndown

import (
	"strconv"
	"strings"
	"unicode"
)

const maxMinor int64 = 1_000_000_000_000_000 - 1

type amountKind int

const (
	amountOK amountKind = iota
	amountMissing
	amountInvalid
	amountScale
	amountNegative
	amountRange
)

// parseMinor converts decimal text to integer minor units.
// Implements: BD-015, DATA-001
// Spec: docs/specs/0002-burndown.md
func parseMinor(text string, scale int) (int64, amountKind) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, amountMissing
	}
	if strings.HasPrefix(text, "-") {
		return 0, amountNegative
	}
	if strings.HasPrefix(text, "+") {
		return 0, amountInvalid
	}
	whole, frac, ok := splitDecimal(text)
	if !ok {
		return 0, amountInvalid
	}
	if len(frac) > scale {
		return 0, amountScale
	}
	for len(frac) < scale {
		frac += "0"
	}
	if whole == "" {
		whole = "0"
	}
	major, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, amountRange
	}
	var minorFrac int64
	if scale > 0 {
		minorFrac, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, amountRange
		}
	}
	factor := pow10(scale)
	if major > maxMinor/factor {
		return 0, amountRange
	}
	value := major*factor + minorFrac
	if value < 0 || value > maxMinor {
		return 0, amountRange
	}
	return value, amountOK
}

func splitDecimal(text string) (string, string, bool) {
	if text == "." {
		return "", "", false
	}
	parts := strings.Split(text, ".")
	if len(parts) > 2 {
		return "", "", false
	}
	whole, frac := parts[0], ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if whole == "" && frac == "" {
		return "", "", false
	}
	if !digits(whole) || !digits(frac) {
		return "", "", false
	}
	return whole, frac, true
}

func digits(value string) bool {
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func pow10(scale int) int64 {
	factor := int64(1)
	for i := 0; i < scale; i++ {
		factor *= 10
	}
	return factor
}

// FormatInput renders a minor-unit amount for a form field, without grouping.
func FormatInput(amount int64, scale int) string {
	if scale < 0 {
		scale = 0
	}
	raw := strconv.FormatInt(amount, 10)
	if scale == 0 {
		return raw
	}
	for len(raw) <= scale {
		raw = "0" + raw
	}
	return raw[:len(raw)-scale] + "." + raw[len(raw)-scale:]
}

// FormatMinor renders a minor-unit amount with grouping and the given scale.
func FormatMinor(amount int64, scale int) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}
	if scale < 0 {
		scale = 0
	}
	raw := strconv.FormatInt(amount, 10)
	if scale == 0 {
		return sign + groupDigits(raw)
	}
	for len(raw) <= scale {
		raw = "0" + raw
	}
	whole := raw[:len(raw)-scale]
	frac := raw[len(raw)-scale:]
	if whole == "" {
		whole = "0"
	}
	return sign + groupDigits(whole) + "." + frac
}

func groupDigits(value string) string {
	if value == "" {
		return "0"
	}
	prefix := len(value) % 3
	var out strings.Builder
	if prefix > 0 {
		out.WriteString(value[:prefix])
		if len(value) > prefix {
			out.WriteByte(',')
		}
	}
	for i := prefix; i < len(value); i += 3 {
		if i > prefix {
			out.WriteByte(',')
		}
		out.WriteString(value[i : i+3])
	}
	return out.String()
}

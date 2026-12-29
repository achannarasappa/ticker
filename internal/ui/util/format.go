package util

import (
	"math"
	"strconv"
	"strings"

	c "github.com/achannarasappa/ticker/v5/internal/common"
)

func getPrecision(f float64) int {

	v := math.Abs(f)

	if v == 0.0 {
		return 2
	}

	if v >= 1000000 {
		return 0
	}

	if v < 10 {
		return 4
	}

	if v < 100 {
		return 3
	}

	if v >= 1000 && f < 0 {
		return 1
	}

	return 2
}

// ConvertFloatToString formats a float as a string including handling large or small numbers
func ConvertFloatToString(f float64, isVariablePrecision bool) string {

	var unit string

	if !isVariablePrecision {
		return strconv.FormatFloat(f, 'f', 2, 64)
	}

	if f > 1000000000000 {
		f /= 1000000000000
		unit = " T"
	}

	if f > 1000000000 {
		f /= 1000000000
		unit = " B"
	}

	if f > 1000000 {
		f /= 1000000
		unit = " M"
	}

	prec := getPrecision(f)

	return strconv.FormatFloat(f, 'f', prec, 64) + unit
}

// NumberFormatter groups the displayed digits after rounding and scaling.
// Keep ConvertFloatToString unchanged for machine-readable output.
func NumberFormatter(separator string) func(float64, bool) string {
	if separator == "" {
		return ConvertFloatToString
	}

	return func(value float64, variable bool) string {
		text := ConvertFloatToString(value, variable)
		if math.IsInf(value, 0) || math.IsNaN(value) {
			return text
		}
		end := strings.IndexAny(text, ". ")
		if end < 0 {
			end = len(text)
		}

		if separator == "." {
			text = strings.Replace(text, ".", ",", 1)
		}

		start := 0
		if strings.HasPrefix(text, "-") {
			start = 1
		}
		if end-start <= 3 {
			return text
		}

		var grouped strings.Builder
		grouped.Grow(len(text) + (end-start-1)/3)
		first := start + (end-start-1)%3 + 1
		grouped.WriteString(text[:first])
		for i := first; i < end; i += 3 {
			grouped.WriteString(separator)
			grouped.WriteString(text[i : i+3])
		}
		grouped.WriteString(text[end:])

		return grouped.String()
	}
}

// ValueText formats a float as a styled string
func ValueText(value float64, styles c.Styles) string {
	if value <= 0.0 {
		return ""
	}

	return styles.Text(NumberFormatter(styles.ThousandsSeparator)(value, false))
}

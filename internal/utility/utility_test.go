package utility

import (
	"strings"
	"testing"
)

func TestCalculate(t *testing.T) {
	for expr, want := range map[string]string{
		"(8+4)*3": "36", " 2 + 3 * 4 ": "14", "1/2/2": "0.25", "7 - 5 - 1": "1", "-.5 * -(4 + 2)": "3", "1 + -2": "-1", "1/3": "≈ 0.333333333333", "0.1+0.2": "0.3", "3/(2-2)": "Cannot divide by zero.", "99999999999999999+1": "100000000000000000"} {
		if got := Lookup("calculate", []string{expr}); got != want {
			t.Error(expr, got, want)
		}
	}
	for _, expr := range []string{"", " ", "()", "3 5", "1-", "2^3", "1e10", "1*foo", "NaN", "Inf", "2(3)", "3..2", "(4+2", "1+2)", "1--+2", "1/0*2+4", "!run", "$(id)", strings.Repeat("1", 21), strings.Repeat("(", 13) + "1" + strings.Repeat(")", 13), strings.Repeat("2+", 32) + "1", strings.Repeat(" ", 129)} {
		if got := calculate(expr); got != usage && got != "Cannot divide by zero." {
			t.Error(expr, got)
		}
	}
}
func TestConvert(t *testing.T) {
	for expr, want := range map[string]string{
		"10 km mi": "6.213711922373 mi", "1 ft cm": "30.48 cm", "1.5 h min": "90 min", "1 lbs g": "453.59237 g", "32 F C": "→ 0 C", "-40 °C °F": "→ -40 F", "0 K C": "-273.15 C", "-1 K c": "absolute zero", "1 usgal ml": "3785.411784 ml", "1 m/s km/h": "3.6 km/h", "1 m kg": "same type", "0 unknown min": "Units", "NaN km mi": "decimal", "0x1 km mi": "decimal"} {
		if got := Lookup("convert", strings.Fields(expr)); !strings.Contains(got, want) {
			t.Error(expr, got, want)
		}
	}
}

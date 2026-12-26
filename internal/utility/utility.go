// Package utility provides offline unit conversion and decimal arithmetic.
package utility

import (
	"math/big"
	"regexp"
	"strings"
)

func Lookup(name string, args []string) string {
	switch name {
	case "calculate":
		if len(args) == 1 {
			return calculate(args[0])
		}
		return "Use ~calculate (8+4)*3."
	case "convert":
		if len(args) == 3 {
			return convert(args[0], args[1], args[2])
		}
		return "Use ~convert 10 km mi."
	}
	return ""
}

type unit struct{ kind, scale, offset string }

var units = map[string]unit{
	"mm": {"length", "0.001", "0"}, "cm": {"length", "0.01", "0"}, "m": {"length", "1", "0"}, "km": {"length", "1000", "0"},
	"in": {"length", "0.0254", "0"}, "ft": {"length", "0.3048", "0"}, "yd": {"length", "0.9144", "0"}, "mi": {"length", "1609.344", "0"},
	"g": {"mass", "1", "0"}, "kg": {"mass", "1000", "0"}, "lb": {"mass", "453.59237", "0"}, "oz": {"mass", "28.349523125", "0"},
	"ms": {"time", "0.001", "0"}, "s": {"time", "1", "0"}, "min": {"time", "60", "0"}, "h": {"time", "3600", "0"}, "d": {"time", "86400", "0"}, "wk": {"time", "604800", "0"},
	"m/s": {"speed", "1", "0"}, "km/h": {"speed", "5/18", "0"}, "mph": {"speed", "0.44704", "0"},
	"ml": {"volume", "0.001", "0"}, "l": {"volume", "1", "0"}, "usgal": {"volume", "3.785411784", "0"}, "usfloz": {"volume", "0.0295735295625", "0"},
	// Temperature uses Kelvin = (input + offset) * scale.
	"c": {"temperature", "1", "273.15"}, "f": {"temperature", "5/9", "459.67"}, "k": {"temperature", "1", "0"},
}
var aliases = map[string]string{
	"lbs": "lb", "sec": "s", "hr": "h", "day": "d", "week": "wk", "kph": "km/h", "kmh": "km/h",
	"°c": "c", "°f": "f", "celsius": "c", "fahrenheit": "f", "kelvin": "k",
	"feet": "ft", "foot": "ft", "inch": "in", "inches": "in", "miles": "mi", "mile": "mi",
	"pounds": "lb", "pound": "lb", "kilograms": "kg", "kilogram": "kg", "meters": "m", "meter": "m",
}

func canonical(s string) string {
	k := strings.ToLower(s)
	if alias, ok := aliases[k]; ok {
		return alias
	}
	return k
}

var validDecimal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$`)

func decimal(s string) *big.Rat {
	if len(s) > 20 || !validDecimal.MatchString(s) {
		return nil
	}
	return rat(s)
}
func rat(s string) *big.Rat { r, _ := new(big.Rat).SetString(s); return r }
func display(v *big.Rat) string {
	if v.IsInt() {
		return v.Num().String()
	}
	text := strings.TrimRight(strings.TrimRight(v.FloatString(12), "0"), ".")
	if text == "0" || text == "-0" {
		return "≈ " + new(big.Float).SetPrec(128).SetRat(v).Text('g', 12)
	}
	if v.Cmp(rat(text)) != 0 {
		return "≈ " + text
	}
	return text
}
func convert(raw, from, to string) string {
	v := decimal(raw)
	if v == nil {
		return "Enter a decimal value up to 20 characters."
	}
	from, to = canonical(from), canonical(to)
	a, b := units[from], units[to]
	if a.kind == "" || b.kind == "" {
		return "Units • mm cm m km in ft yd mi • g kg lb oz • ms s min h d wk • m/s km/h mph • ml l usgal usfloz • C F K"
	}
	if a.kind != b.kind {
		return "Choose units of the same type."
	}
	v.Add(v, rat(a.offset))
	v.Mul(v, rat(a.scale))
	if a.kind == "temperature" && v.Sign() < 0 {
		return "Temperature below absolute zero."
	}
	v.Quo(v, rat(b.scale))
	v.Sub(v, rat(b.offset))
	if a.kind == "temperature" {
		from = strings.ToUpper(from)
		to = strings.ToUpper(to)
	}
	return raw + " " + from + " → " + display(v) + " " + to
}

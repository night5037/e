package utility

import (
	"math/big"
	"strings"
)

const usage = "Use decimals, +, -, *, / and parentheses up to 128 characters."

type parser struct {
	rest  string
	terms int
	err   string
}

func calculate(s string) string {
	if len(s) > 128 {
		return usage
	}
	p := parser{rest: s}
	v := p.sum(0)
	if p.err != "" {
		return p.err
	}
	if v == nil || strings.TrimSpace(p.rest) != "" {
		return usage
	}
	if v.Num().BitLen() > 512 || v.Denom().BitLen() > 512 {
		return "Result too large."
	}
	return display(v)
}

func (p *parser) take(chars string) byte {
	p.rest = strings.TrimLeft(p.rest, " ")
	if p.rest == "" || strings.IndexByte(chars, p.rest[0]) < 0 {
		return 0
	}
	op := p.rest[0]
	p.rest = p.rest[1:]
	return op
}
func (p *parser) sum(depth int) *big.Rat {
	v := p.product(depth)
	for v != nil {
		op := p.take("+-")
		if op == 0 {
			break
		}
		b := p.product(depth)
		if b == nil {
			return nil
		}
		if op == '+' {
			v.Add(v, b)
		} else {
			v.Sub(v, b)
		}
	}
	return v
}
func (p *parser) product(depth int) *big.Rat {
	v := p.atom(depth)
	for v != nil {
		op := p.take("*/")
		if op == 0 {
			break
		}
		b := p.atom(depth)
		if b == nil {
			return nil
		}
		if op == '*' {
			v.Mul(v, b)
		} else {
			if b.Sign() == 0 {
				p.err = "Cannot divide by zero."
				return nil
			}
			v.Quo(v, b)
		}
	}
	return v
}
func (p *parser) atom(depth int) *big.Rat {
	sign := p.take("+-")
	var v *big.Rat
	if p.take("(") != 0 {
		if depth >= 12 {
			return nil
		}
		v = p.sum(depth + 1)
		if p.take(")") == 0 {
			return nil
		}
	} else {
		p.terms++
		if p.terms > 32 {
			return nil
		}
		n := 0
		for n < len(p.rest) && ((p.rest[n] >= '0' && p.rest[n] <= '9') || p.rest[n] == '.') {
			n++
		}
		v = decimal(p.rest[:n])
		p.rest = p.rest[n:]
	}
	if v != nil && sign == '-' {
		v.Neg(v)
	}
	return v
}

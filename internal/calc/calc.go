package calc

import (
	"fmt"
	"math"
	"strconv"
	"unicode"
)

type parser struct {
	s     []rune
	i     int
	nodes int
}

func Evaluate(input string) (float64, error) {
	if len(input) == 0 || len(input) > 512 {
		return 0, fmt.Errorf("expression must be 1..512 characters")
	}
	p := &parser{s: []rune(input)}
	v, err := p.expression(0)
	if err != nil {
		return 0, err
	}
	p.space()
	if p.i != len(p.s) {
		return 0, fmt.Errorf("unexpected character %q at position %d", p.s[p.i], p.i+1)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("result is outside the supported numeric range")
	}
	return v, nil
}

func (p *parser) space() {
	for p.i < len(p.s) && unicode.IsSpace(p.s[p.i]) {
		p.i++
	}
}
func (p *parser) step() error {
	p.nodes++
	if p.nodes > 256 {
		return fmt.Errorf("expression is too complex")
	}
	return nil
}
func (p *parser) expression(minBP int) (float64, error) {
	if err := p.step(); err != nil {
		return 0, err
	}
	p.space()
	var left float64
	if p.i >= len(p.s) {
		return 0, fmt.Errorf("expected a number")
	}
	switch p.s[p.i] {
	case '+':
		p.i++
		left, _ = p.expression(25)
	case '-':
		p.i++
		v, err := p.expression(25)
		if err != nil {
			return 0, err
		}
		left = -v
	case '(':
		p.i++
		v, err := p.expression(0)
		if err != nil {
			return 0, err
		}
		p.space()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		p.i++
		left = v
	default:
		start := p.i
		dot := false
		for p.i < len(p.s) {
			c := p.s[p.i]
			if c >= '0' && c <= '9' {
				p.i++
				continue
			}
			if c == '.' && !dot {
				dot = true
				p.i++
				continue
			}
			break
		}
		if start == p.i {
			return 0, fmt.Errorf("expected a number at position %d", p.i+1)
		}
		v, err := strconv.ParseFloat(string(p.s[start:p.i]), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number: %w", err)
		}
		left = v
	}
	for {
		p.space()
		if p.i >= len(p.s) {
			break
		}
		op := p.s[p.i]
		lbp, rbp := 0, 0
		switch op {
		case '+', '-':
			lbp, rbp = 10, 11
		case '*', '/', '%':
			lbp, rbp = 20, 21
		case '^':
			lbp, rbp = 30, 30
		default:
			return left, nil
		}
		if lbp < minBP {
			break
		}
		p.i++
		right, err := p.expression(rbp)
		if err != nil {
			return 0, err
		}
		switch op {
		case '+':
			left += right
		case '-':
			left -= right
		case '*':
			left *= right
		case '/':
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		case '%':
			if right == 0 {
				return 0, fmt.Errorf("modulo by zero")
			}
			left = math.Mod(left, right)
		case '^':
			left = math.Pow(left, right)
		}
		if math.IsNaN(left) || math.IsInf(left, 0) {
			return 0, fmt.Errorf("result is outside the supported numeric range")
		}
	}
	return left, nil
}

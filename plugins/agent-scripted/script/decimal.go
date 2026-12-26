package script

import (
	"errors"
	"math/big"
	"regexp"
	"strings"
)

var (
	errNotDecimal = errors.New("not a decimal")
	decimalForm   = regexp.MustCompile(`^\d+(\.\d+)?$`)
)

// decimal reads a decimal of the contract, exactly.
func decimal(s string) (*big.Rat, error) {
	if !decimalForm.MatchString(s) {
		return nil, errNotDecimal
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, errNotDecimal
	}
	return r, nil
}

// text writes a number that has a finite decimal form, as every sum, difference and
// product of decimals does.
func text(r *big.Rat) string {
	digits, exact := r.FloatPrec()
	if !exact {
		digits = centDigits
	}
	return r.FloatString(digits)
}

const (
	centDigits = 2
	cents      = 100
)

func ratio(a, b int64) *big.Rat { return big.NewRat(a, b) }

func product(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }

// floor returns the whole number at or under a number that isn't negative.
func floor(r *big.Rat) *big.Rat {
	return new(big.Rat).SetInt(new(big.Int).Quo(r.Num(), r.Denom()))
}

// ceil returns the whole number at or above a number that isn't negative.
func ceil(r *big.Rat) *big.Rat {
	down := floor(r)
	if down.Cmp(r) == 0 {
		return down
	}
	return down.Add(down, ratio(1, 1))
}

// floorCents and ceilCents round a price to hundredths.
func floorCents(r *big.Rat) *big.Rat {
	return new(big.Rat).Quo(floor(product(r, ratio(cents, 1))), ratio(cents, 1))
}

func ceilCents(r *big.Rat) *big.Rat {
	return new(big.Rat).Quo(ceil(product(r, ratio(cents, 1))), ratio(cents, 1))
}

// slug writes s in the letters an intent's ID may have, at most longest of them.
func slug(s string, longest int) string {
	out := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, strings.ToLower(s))
	return out[:min(len(out), longest)]
}

package kernel

// MinorPlaces returns how many digits after the decimal point an amount of c has when it is
// paid (ISO 4217): two for PLN, whose minor unit is the grosz.
func (c Currency) MinorPlaces() int32 {
	const none, usual, thousandth = 0, 2, 3
	switch c.code {
	case "CLP", "ISK", "JPY", "KRW", "VND":
		return none
	case "BHD", "JOD", "KWD", "OMR", "TND":
		return thousandth
	}
	return usual
}

// MinorDown returns m without what is less than its currency's minor unit, toward zero.
func (m Money) MinorDown() Money {
	return NewMoney(Decimal{v: m.amount.v.Truncate(m.currency.MinorPlaces())}, m.currency)
}

// MinorUp returns m with what is less than its currency's minor unit counted as a whole one,
// away from zero.
func (m Money) MinorUp() Money {
	down := m.MinorDown()
	if m.amount.Cmp(down.amount) == 0 {
		return m
	}
	unit := NewDecimal(int64(m.Sign()), -m.currency.MinorPlaces())
	return NewMoney(down.amount.Add(unit), m.currency)
}

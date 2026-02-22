package domain

import "math/big"

type Money struct {
	value *big.Rat
}

func NewMoney(numerator, denominator int64) *Money {
	return &Money{value: big.NewRat(numerator, denominator)}
}

func NewMoneyFromFloat(amount float64) *Money {
	r := new(big.Rat).SetFloat64(amount)
	return &Money{value: r}
}

func (m *Money) Numerator() int64 {
	return m.value.Num().Int64()
}

func (m *Money) Denominator() int64 {
	return m.value.Denom().Int64()
}

func (m *Money) Rat() *big.Rat {
	return new(big.Rat).Set(m.value)
}

func (m *Money) Float64() float64 {
	f, _ := m.value.Float64()
	return f
}

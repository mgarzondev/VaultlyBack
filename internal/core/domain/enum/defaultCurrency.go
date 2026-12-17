package enum

type Currency string

const (
	CurrencyCOP Currency = "COP"
	CurrencyUSD Currency = "USD"
)

func (c Currency) IsValid() bool {
	switch c {
	case CurrencyCOP, CurrencyUSD:
		return true
	default:
		return false
	}
}
package enum

type CategoryIconSelected string

const (
	ICONFOOD      CategoryIconSelected = "ICONFOOD"
	ICONTRANSPORT CategoryIconSelected = "ICONTRANSPORT"
	ICONFINANCE   CategoryIconSelected = "ICONFINANCE"
	ICONLIFESTYLE CategoryIconSelected = "ICONLIFESTYLE"
	ICONOTHER     CategoryIconSelected = "ICONOTHER"
)

func (i CategoryIconSelected) isValid() bool {
	switch i {
	case ICONFOOD, ICONTRANSPORT, ICONFINANCE, ICONLIFESTYLE, ICONOTHER:
		return true
	default:
		return false
	}
}

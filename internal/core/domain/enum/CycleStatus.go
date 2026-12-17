package enum

type CycleStatus string

const (
	ACTIVE CycleStatus = "ACTIVE"
	CLOSED CycleStatus = "CLOSED"
)

func (c CycleStatus) isValid() bool {
	switch c {
	case ACTIVE, CLOSED:
		return true
	default:
		return false
	}
}

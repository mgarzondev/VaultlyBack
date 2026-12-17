package enum

type PeriodType string

const (
	BIWEEKLY PeriodType = "BIWEEKLY"
	MONTHLY  PeriodType = "MONTHLY"
)

func (t PeriodType) String() bool {
	switch t {
	case BIWEEKLY, MONTHLY:
		return true
	default:
		return false
	}
}

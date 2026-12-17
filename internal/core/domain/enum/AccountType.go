package enum

type AccountType string

const (
	SAVINGS AccountType = "SAVINGS"
	CREDIT  AccountType = "CREDIT"
)

func (at AccountType) isValid() bool {
	switch at {
	case SAVINGS, CREDIT:
		return true
	default:
		return false
	}
}

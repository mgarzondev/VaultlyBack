package enum

type TransactionSource string

const (
	MANUAL              TransactionSource = "MANUAL"
	NOTIFICATION_PARSER TransactionSource = "NOTIFICATION_PARSER"
	SYSTEM_TRANSFER     TransactionSource = "SYSTEM_TRANSFER"
)

func (tS TransactionSource) isValid() bool {
	switch tS {
	case MANUAL, NOTIFICATION_PARSER, SYSTEM_TRANSFER:

		return true
	default:

		return false
	}
}

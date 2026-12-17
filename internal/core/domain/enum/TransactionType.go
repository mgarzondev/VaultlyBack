package enum

type TransactionType string

const (
	INCOME              TransactionType = "INCOME"
	EXPENSE             TransactionType = "EXPENSE"
	CREDIT_CARD_PAYMENT TransactionType = "CREDIT_CARD_PAYMENT"
	TRANSFER            TransactionType = "TRANSFER"
)

func (tT TransactionType) isValid() bool {
	switch tT {
	case INCOME, EXPENSE, CREDIT_CARD_PAYMENT, TRANSFER:
		return true
	default:
		return false
	}
}

package entities

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/google/uuid"
	"github.com/mgarzondev/VaultlyBack/internal/core/domain/enum"
)

type Account struct {
	Id          uuid.UUID
	UserId      uuid.UUID
	Name        string
	Type        enum.AccountType
	Currency    enum.Currency
	Balance     *decimal.Decimal
	CreditLimit *decimal.Decimal
	AvailableBalance   *decimal.Decimal
	CutoffDay *int /* Día de corte para cuentas de credito */
	PaymentDueDay *int /* Día de pago para cuentas de credito */
	IsActive bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

/*
	Reglas de Negocio:
	1.Si type == SAVINGS:
		CreditLimit, AvailableBalance, CutOffDay y PaymentDueDay deben ser nil
	2.Si type == CREDIT:
		AvailableBalance nunca puede ser menor a 0 ni superar CreditLimit al recibir un pago
*/


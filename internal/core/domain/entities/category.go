package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/mgarzondev/VaultlyBack/internal/core/domain/enum"
	"github.com/shopspring/decimal"
)

/* Define las agrupaciones de presupuesto del usuario */
type Category struct {
	Id           uuid.UUID
	UserId       uuid.UUID
	AccountId    *uuid.UUID /* nil si aplica a todas las cuentas del usuario; con id si aplica solo a una cuenta especifica */
	Name         string
	Icon         enum.CategoryIconSelected
	Color        enum.ColorSelected
	BudgetAmount decimal.Decimal
	Currency     enum.Currency
	PeriodType   enum.PeriodType
	isActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

/*
	Reglas de negocio:
 		1. Si AccountId != nil, esa cuenta debe pertenecer al mismo UserId
*/

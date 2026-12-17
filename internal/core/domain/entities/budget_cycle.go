package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/mgarzondev/VaultlyBack/internal/core/domain/enum"
	"github.com/shopspring/decimal"
)

/* Resuelve el reinicio periódico y la consulta histórica de los ultimos 3 ciclos cerrados más el ciclo vigente */

type BudgetCycle struct {
	Id          uuid.UUID
	CategoryId  uuid.UUID
	StartDate   time.Time
	EndDate     time.Time
	BudgetLimit decimal.Decimal
	SpentAmount decimal.Decimal
	Status      enum.CycleStatus
	CreatedAt   time.Time
}

/*
	Reglas de negocio:
		1.Solo existe un ciclo ACTIVE por categoría en un rango de fechas
		2.El sistema conserva el ciclo ACTIVE y hasta los 3 ultimos ciclos CLOSED por categoría para consulta de transacciones históricas.
		3.RemainingAmount() (Metodo de dominio) = BudgetLimit - SpentAmount
*/

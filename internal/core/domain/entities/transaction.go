package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/mgarzondev/VaultlyBack/internal/core/domain/enum"
	"github.com/shopspring/decimal"
)

/* Registra cada movimiento monetario, incluyendo ingresos, gastos, pagos de tarjeta y transferencias entre cuentas propias. */
type Transaction struct {
	Id                uuid.UUID
	UserId            uuid.UUID
	AccountId         uuid.UUID
	CategoryId        *uuid.UUID /* obligatorio solo en EXPENSE; nil en INCOME o TRANSFER */
	BudgetCycleId     uuid.UUID  /* vincula el gasto al ciclo exacto en el que ocurrió */
	Type              enum.TransactionType
	Amount            decimal.Decimal
	Currency          enum.Currency
	Description       *string
	OccurredAt        *time.Time             /* fecha y hora real de la transacción */
	TransferGroupId   *uuid.UUID             /* Para pagos o tipos de de transacción TRANSFER de una cuenta a otra o pagos de tarjetas */
	Source            enum.TransactionSource /* Pensado para la lectura de notificaciones de Android/Google Wallet */
	ExternalReference *string                /* Identificador único externo para evitar duplicados al capturar notificaciones bancarias */
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

/*
	Reglas de negocio:
	1.Una transacción apunta máximo a una (1) categoría.
	2.Ingreso (INCOME) solo válido en cuentas SAVINGS o de Account.AvailableBalance (Si es CREDIT) y suma Amount a
	BudgetCycle.SpendAmount.
	3.Pago de tarjeta (CARD_PAYMENT) / Transferencia (TRANSFER): genera dos registros con el mismo TransferGroupID
	(débito en cuenta origen SAVINGS y abono/liberación de cupo en cuenta destino CREDIT o SAVINGS) sin afectar ningún BudgetCycle.
	4.Edición/Eliminación siempre revierte el impacto previo y aplica el nuevo dentro de una transacción átomica.
*/

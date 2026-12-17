package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/mgarzondev/VaultlyBack/internal/core/domain/enum"
)

type User struct {
	Id              uuid.UUID
	Email           string
	PasswordHash    *string
	GoogleID        *string
	FullName        string
	Surname         string
	FCMToken        *string
	DefaultCurrency enum.Currency
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

/*
	Regla de negocio
	1. Debe tener al menos PasswordHash o GoogleID (Nunca ambos nulos)
*/

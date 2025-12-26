package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	PasswordHash string
	IsActive     bool
	LastLogin    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type System struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	DisplayName string
	Description *string
	Pronouns    *string
	TotalAlters int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Alter struct {
	ID               uuid.UUID
	SystemID         uuid.UUID
	Name             string
	IsHost           bool
	IsActive         bool
	TotalSessions    int
	FrontTimeSeconds int64
	Notes            *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type AlterProfile struct {
	AlterID     uuid.UUID
	ApparentAge *int
	Role        *string
	Triggers    *string
	Traits      any
	Color       *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Tag struct {
	ID              uuid.UUID
	SystemID        uuid.UUID
	Name            string
	Description     *string
	Color           *string
	IsSystemDefined bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AlterTag struct {
	AlterID   uuid.UUID
	TagID     uuid.UUID
	Note      *string
	AddedAt   time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type FrontHistory struct {
	ID              uuid.UUID
	AlterID         uuid.UUID
	EnteredAt       time.Time
	ExitedAt        *time.Time
	DurationSeconds int64
	Source          *string
	Note            *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Setting struct {
	ID          uuid.UUID
	SystemID    uuid.UUID
	Scope       string
	Key         string
	Value       any
	IsSensitive bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type AuditLog struct {
	ID            int64
	TableName     string
	Action        string
	RecordPK      any
	OldData       any
	NewData       any
	ChangedFields any
	ActorUserID   *uuid.UUID
	RequestID     *string
	OccurredAt    time.Time
}

type TagAnalyticsRow struct {
	TagID               uuid.UUID
	TagName             string
	AltersCount          int
	SessionsCount        int
	TotalFrontTimeSeconds int64
}



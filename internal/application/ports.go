package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type UserRepo interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	GetByUsername(ctx context.Context, username string) (domain.User, error)
	List(ctx context.Context, p Pagination) ([]domain.User, int, error)
	Update(ctx context.Context, id uuid.UUID, patch UserPatch) (domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateLastLogin(ctx context.Context, id uuid.UUID, t time.Time) error
}

type SystemRepo interface {
	Create(ctx context.Context, s domain.System) (domain.System, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.System, error)
	List(ctx context.Context, p Pagination) ([]domain.System, int, error)
	Update(ctx context.Context, id uuid.UUID, patch SystemPatch) (domain.System, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type AlterRepo interface {
	Create(ctx context.Context, a domain.Alter) (domain.Alter, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Alter, error)
	ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Alter, int, error)
	Update(ctx context.Context, id uuid.UUID, patch AlterPatch) (domain.Alter, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type AlterProfileRepo interface {
	GetByAlterID(ctx context.Context, alterID uuid.UUID) (domain.AlterProfile, error)
	Upsert(ctx context.Context, profile domain.AlterProfile) (domain.AlterProfile, error)
	Delete(ctx context.Context, alterID uuid.UUID) error
}

type TagRepo interface {
	Create(ctx context.Context, t domain.Tag) (domain.Tag, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Tag, error)
	ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Tag, int, error)
	Update(ctx context.Context, id uuid.UUID, patch TagPatch) (domain.Tag, error)
	Delete(ctx context.Context, id uuid.UUID) error
	AnalyticsBySystem(ctx context.Context, systemID uuid.UUID, from, to *time.Time, p Pagination) ([]domain.TagAnalyticsRow, int, error)
}

type AlterTagRepo interface {
	Create(ctx context.Context, at domain.AlterTag) (domain.AlterTag, error)
	Get(ctx context.Context, alterID, tagID uuid.UUID) (domain.AlterTag, error)
	ListByAlter(ctx context.Context, alterID uuid.UUID, p Pagination) ([]domain.AlterTag, int, error)
	Delete(ctx context.Context, alterID, tagID uuid.UUID) error
}

type FrontHistoryRepo interface {
	Create(ctx context.Context, fh domain.FrontHistory) (domain.FrontHistory, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.FrontHistory, error)
	ListByAlter(ctx context.Context, alterID uuid.UUID, p Pagination) ([]domain.FrontHistory, int, error)
	Update(ctx context.Context, id uuid.UUID, patch FrontHistoryPatch) (domain.FrontHistory, error)
	Delete(ctx context.Context, id uuid.UUID) error
	BatchCreate(ctx context.Context, items []domain.FrontHistory, continueOnError bool) (inserted int, failed int, errs []BatchItemError, err error)
}

type BatchItemError struct {
	Index int
	Err   error
}

type SettingRepo interface {
	Create(ctx context.Context, s domain.Setting) (domain.Setting, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Setting, error)
	ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Setting, int, error)
	Update(ctx context.Context, id uuid.UUID, patch SettingPatch) (domain.Setting, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type AuditLogRepo interface {
	List(ctx context.Context, p Pagination) ([]domain.AuditLog, int, error)
}

type UserPatch struct {
	Email    *string
	IsActive *bool
}

type SystemPatch struct {
	DisplayName *string
	Description *string
	Pronouns    *string
}

type AlterPatch struct {
	Name     *string
	IsHost   *bool
	IsActive *bool
	Notes    *string
}

type TagPatch struct {
	Name            *string
	Description     *string
	Color           *string
	IsSystemDefined *bool
}

type FrontHistoryPatch struct {
	EnteredAt       *time.Time
	ExitedAt        *time.Time
	DurationSeconds int64
	Source          *string
	Note            *string
}

type SettingPatch struct {
	Value       any
	IsSensitive *bool
}



package application

import (
	"context"

	"super-duper-system-try-2/internal/domain"
)

type AuditLogUseCase struct {
	Repo AuditLogRepo
}

func (uc AuditLogUseCase) List(ctx context.Context, p Pagination) ([]domain.AuditLog, int, error) {
	return uc.Repo.List(ctx, p)
}



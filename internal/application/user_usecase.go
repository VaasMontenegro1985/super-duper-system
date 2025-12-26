package application

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"super-duper-system-try-2/internal/domain"
)

type UserUseCase struct {
	Repo UserRepo
}

func (uc UserUseCase) Create(ctx context.Context, username, email, password string) (domain.User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(email)
	if username == "" || email == "" || password == "" {
		return domain.User{}, ErrBadRequest
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	u := domain.User{
		ID:           uuid.New(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		IsActive:     true,
	}
	return uc.Repo.Create(ctx, u)
}

func (uc UserUseCase) Login(ctx context.Context, username, password string) (domain.User, error) {
	if strings.TrimSpace(username) == "" || password == "" {
		return domain.User{}, ErrUnauthorized
	}

	u, err := uc.Repo.GetByUsername(ctx, username)
	if err != nil {
		if err == ErrNotFound {
			return domain.User{}, ErrUnauthorized
		}
		return domain.User{}, err
	}
	if !u.IsActive {
		return domain.User{}, ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return domain.User{}, ErrUnauthorized
	}

	now := time.Now().UTC()
	if err := uc.Repo.UpdateLastLogin(ctx, u.ID, now); err != nil {
		return domain.User{}, err
	}
	u.LastLogin = &now
	return u, nil
}

func (uc UserUseCase) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc UserUseCase) List(ctx context.Context, p Pagination) ([]domain.User, int, error) {
	return uc.Repo.List(ctx, p)
}

func (uc UserUseCase) Update(ctx context.Context, id uuid.UUID, patch UserPatch) (domain.User, error) {
	return uc.Repo.Update(ctx, id, patch)
}

func (uc UserUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}



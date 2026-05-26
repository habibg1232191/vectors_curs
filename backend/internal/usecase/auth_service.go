package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"
	"vectors_curs/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(ctx context.Context, email, password string) (string, error)
	Register(ctx context.Context, user *domain.User, role string) (string, error)
}

type authService struct {
	users    repo.UserRepo
	roles    repo.RoleRepo
	logs     repo.LogRepo
	jwtManager *jwt.Manager
}

func NewAuthService(users repo.UserRepo, roles repo.RoleRepo, logs repo.LogRepo, jwtManager *jwt.Manager) AuthService {
	return &authService{users: users, roles: roles, logs: logs, jwtManager: jwtManager}
}

func (a *authService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := a.users.GetUserByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return "", domain.ErrInvalidPassword
	}
	if !user.IsActive {
		return "", domain.ErrForbidden
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", domain.ErrInvalidPassword
	}
	roles := user.Roles
	if len(roles) == 0 {
		roles, err = a.roles.GetRoleByUserID(ctx, user.ID)
		if err != nil {
			return "", err
		}
	}
	_ = a.users.UpdateLastLogin(ctx, user.ID)
	_ = a.logs.Write(ctx, &user.ID, "login", email)

	token, err := a.jwtManager.Issue(user.ID, roles)
	if err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}
	return token, nil
}

func (a *authService) Register(ctx context.Context, user *domain.User, role string) (string, error) {
	if len(user.Password) < 6 {
		return "", domain.ErrWeakPassword
	}
	user.Email = strings.TrimSpace(user.Email)
	if err := validateEmail(user.Email); err != nil {
		return "", domain.ErrInvalidInput
	}
	if role == "" {
		role = "student"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user.Password = string(hash)
	user.IsActive = true

	created, err := a.users.CreateUser(ctx, user)
	if err != nil {
		return "", err
	}
	if err := a.roles.AddRoleToUser(ctx, created.ID, role); err != nil {
		slog.Warn("assign role failed", "error", err)
	}
	_ = a.logs.Write(ctx, &created.ID, "register", user.Email)

	return a.jwtManager.Issue(created.ID, []string{role})
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("invalid email")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return fmt.Errorf("invalid email")
	}
	return nil
}

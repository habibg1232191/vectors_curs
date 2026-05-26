package usecase

import (
	"context"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AdminService interface {
	ListUsers(ctx context.Context, roleFilter string) ([]domain.User, error)
	CreateUser(ctx context.Context, u *domain.User, role string) (*domain.User, error)
	UpdateUser(ctx context.Context, u *domain.User, roles []string) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string) error

	ListGroups(ctx context.Context) ([]domain.Group, error)
	CreateGroup(ctx context.Context, name string, curatorID, disciplineID uuid.UUID) (*domain.Group, error)
	UpdateGroup(ctx context.Context, id uuid.UUID, name string, curatorID, disciplineID uuid.UUID) error
	DeleteGroup(ctx context.Context, id uuid.UUID) error
	AddStudentToGroup(ctx context.Context, groupID, studentID uuid.UUID) error
	AssignTeacherToGroup(ctx context.Context, groupID, teacherID uuid.UUID) error

	ListDisciplines(ctx context.Context) ([]domain.Discipline, error)
	CreateDiscipline(ctx context.Context, name, description string) (*domain.Discipline, error)

	ListLogs(ctx context.Context, limit int) ([]repo.ActionLog, error)
	ExportResults(ctx context.Context) ([]domain.TestResult, error)
}

type adminService struct {
	users       repo.UserRepo
	roles       repo.RoleRepo
	groups      repo.GroupRepo
	disciplines repo.DisciplineRepo
	attempts    repo.AttemptRepo
	logs        repo.LogRepo
}

func NewAdminService(
	users repo.UserRepo,
	roles repo.RoleRepo,
	groups repo.GroupRepo,
	disciplines repo.DisciplineRepo,
	attempts repo.AttemptRepo,
	logs repo.LogRepo,
) AdminService {
	return &adminService{
		users: users, roles: roles, groups: groups,
		disciplines: disciplines, attempts: attempts, logs: logs,
	}
}

func (a *adminService) ensureAdmin(ctx context.Context, userID uuid.UUID) error {
	roles, err := a.roles.GetRoleByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if !domain.UserIsAdmin(roles) {
		return domain.ErrForbidden
	}
	return nil
}

func (a *adminService) ListUsers(ctx context.Context, roleFilter string) ([]domain.User, error) {
	users, err := a.users.ListUsers(ctx, roleFilter)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i].Password = ""
	}
	return users, nil
}

func (a *adminService) CreateUser(ctx context.Context, u *domain.User, role string) (*domain.User, error) {
	if len(u.Password) < 6 {
		return nil, domain.ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u.Password = string(hash)
	u.IsActive = true
	created, err := a.users.CreateUser(ctx, u)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = "student"
	}
	_ = a.roles.AddRoleToUser(ctx, created.ID, role)
	created.Roles = []string{role}
	created.Password = ""
	return created, nil
}

func (a *adminService) UpdateUser(ctx context.Context, u *domain.User, roles []string) error {
	if err := a.users.UpdateUser(ctx, u); err != nil {
		return err
	}
	if len(roles) > 0 {
		return a.roles.SetUserRoles(ctx, u.ID, roles)
	}
	return nil
}

func (a *adminService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	return a.users.DeleteUser(ctx, userID)
}

func (a *adminService) ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	if len(newPassword) < 6 {
		return domain.ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return a.users.UpdatePassword(ctx, userID, string(hash))
}

func (a *adminService) ListGroups(ctx context.Context) ([]domain.Group, error) {
	return a.groups.List(ctx)
}

func (a *adminService) CreateGroup(ctx context.Context, name string, curatorID, disciplineID uuid.UUID) (*domain.Group, error) {
	return a.groups.CreateGroup(ctx, name, curatorID, disciplineID)
}

func (a *adminService) UpdateGroup(ctx context.Context, id uuid.UUID, name string, curatorID, disciplineID uuid.UUID) error {
	return a.groups.Update(ctx, id, name, curatorID, disciplineID)
}

func (a *adminService) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	return a.groups.Delete(ctx, id)
}

func (a *adminService) AddStudentToGroup(ctx context.Context, groupID, studentID uuid.UUID) error {
	if _, err := a.groups.GetByID(ctx, groupID); err != nil {
		return err
	}
	return a.users.SetGroup(ctx, studentID, &groupID)
}

func (a *adminService) AssignTeacherToGroup(ctx context.Context, groupID, teacherID uuid.UUID) error {
	g, err := a.groups.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	return a.groups.Update(ctx, groupID, g.Name, teacherID, g.Discipline)
}

func (a *adminService) ListDisciplines(ctx context.Context) ([]domain.Discipline, error) {
	return a.disciplines.List(ctx)
}

func (a *adminService) CreateDiscipline(ctx context.Context, name, description string) (*domain.Discipline, error) {
	return a.disciplines.Create(ctx, name, description)
}

func (a *adminService) ListLogs(ctx context.Context, limit int) ([]repo.ActionLog, error) {
	return a.logs.List(ctx, limit)
}

func (a *adminService) ExportResults(ctx context.Context) ([]domain.TestResult, error) {
	return a.attempts.ListForTeacher(ctx, nil, nil, nil)
}

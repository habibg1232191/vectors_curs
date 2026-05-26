package postgres

import (
	"context"
	"database/sql"
	"errors"
	"vectors_curs/internal/domain"
	"vectors_curs/internal/repo"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type userPostgresRepo struct {
	db *sql.DB
}

var _ repo.UserRepo = (*userPostgresRepo)(nil)

func NewUserPostgresRepo(db *sql.DB) repo.UserRepo {
	return &userPostgresRepo{db: db}
}

func (r *userPostgresRepo) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	query := `
		INSERT INTO users(name, email, password, group_id)
		VALUES($1, $2, $3, $4)
		RETURNING id, created_at`
	err := r.db.QueryRowContext(ctx, query,
		user.Name, user.Email, user.Password, user.GroupID,
	).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, domain.ErrUserAlreadyExists
		}
		return nil, err
	}
	return user, nil
}

func (r *userPostgresRepo) GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.password, u.group_id, u.created_at, u.last_login, u.is_active,
		       COALESCE(g.name, '')
		FROM users u
		LEFT JOIN groups g ON g.id = u.group_id
		WHERE u.id = $1`
	var user domain.User
	var lastLogin sql.NullTime
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.GroupID,
		&user.CreatedAt, &lastLogin, &user.IsActive, &user.GroupName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}
	user.Roles, err = r.loadRoles(ctx, userID)
	return &user, err
}

func (r *userPostgresRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.password, u.group_id, u.created_at, u.last_login, u.is_active,
		       COALESCE(g.name, '')
		FROM users u
		LEFT JOIN groups g ON g.id = u.group_id
		WHERE u.email = $1`
	var user domain.User
	var lastLogin sql.NullTime
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.GroupID,
		&user.CreatedAt, &lastLogin, &user.IsActive, &user.GroupName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}
	user.Roles, err = r.loadRoles(ctx, user.ID)
	return &user, err
}

func (r *userPostgresRepo) ListUsers(ctx context.Context, roleFilter string) ([]domain.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.group_id, u.created_at, u.last_login, u.is_active,
		       COALESCE(g.name, '')
		FROM users u
		LEFT JOIN groups g ON g.id = u.group_id`
	args := []any{}
	if roleFilter != "" {
		query += `
		WHERE EXISTS (
			SELECT 1 FROM roles r WHERE r.user_id = u.id AND r.kind = $1
		)`
		args = append(args, roleFilter)
	}
	query += ` ORDER BY u.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		var lastLogin sql.NullTime
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Email, &u.GroupID, &u.CreatedAt, &lastLogin, &u.IsActive, &u.GroupName,
		); err != nil {
			return nil, err
		}
		if lastLogin.Valid {
			u.LastLogin = &lastLogin.Time
		}
		u.Roles, err = r.loadRoles(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *userPostgresRepo) UpdateUser(ctx context.Context, user *domain.User) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users SET name = $2, email = $3, group_id = $4, is_active = $5
		WHERE id = $1`,
		user.ID, user.Name, user.Email, user.GroupID, user.IsActive,
	)
	return err
}

func (r *userPostgresRepo) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userPostgresRepo) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET password = $2 WHERE id = $1`, userID, passwordHash)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userPostgresRepo) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET last_login = NOW() WHERE id = $1`, userID)
	return err
}

func (r *userPostgresRepo) SetGroup(ctx context.Context, userID uuid.UUID, groupID *uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET group_id = $2 WHERE id = $1`, userID, groupID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userPostgresRepo) loadRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT kind FROM roles WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

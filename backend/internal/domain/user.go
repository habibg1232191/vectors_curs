package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	GroupID   *uuid.UUID
	Name      string
	Email     string
	Password  string
	IsActive  bool
	CreatedAt time.Time
	LastLogin *time.Time
	Roles     []string
	GroupName string
}

func UserIsAdmin(role []string) bool {
	return checkRole(role, "admin")
}

func UserIsTeacher(role []string) bool {
	return checkRole(role, "teacher")
}

func UserIsStudent(role []string) bool {
	return checkRole(role, "student")
}

func checkRole(role []string, targetCheckRole string) bool {
	for _, r := range role {
		if r == targetCheckRole {
			return true
		}
	}
	return false
}

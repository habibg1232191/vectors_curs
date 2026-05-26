package domain

import "errors"

var (
	ErrNotFound     = errors.New("entity not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

var (
    ErrUserNotFound      = errors.New("user not found")
    ErrUserAlreadyExists = errors.New("user already exists")
    ErrInvalidPassword   = errors.New("invalid password")
    ErrWeakPassword      = errors.New("password too weak")
)

var (
    ErrTestNotFound       = errors.New("test not found")
    ErrTestAlreadyStarted = errors.New("test already started")
    ErrTestAlreadyFinished = errors.New("test already finished")
)

var (
    ErrGroupNotFound = errors.New("group not found")
    ErrGroupFull     = errors.New("group is full")
)
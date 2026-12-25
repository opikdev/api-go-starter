package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/opikdev/api-go-starter/internal/api"
	"github.com/opikdev/api-go-starter/internal/auth"
	"github.com/opikdev/api-go-starter/internal/problem"
	"github.com/opikdev/api-go-starter/internal/publicid"
	"github.com/opikdev/api-go-starter/internal/store"
)

func presentUser(id, email string, createdAt time.Time) api.User {
	return api.User{Id: id, Email: email, CreatedAt: createdAt.UTC()}
}

func (h *handlers) CreateUser(ctx context.Context, request api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	email := strings.ToLower(string(request.Body.Email))
	hash, err := auth.HashPassword(request.Body.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user, err := h.queries.CreateUser(ctx, store.CreateUserParams{Email: email, PasswordHash: hash})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, problem.New(problem.EmailTaken, email+" is already registered. Log in instead.")
	}
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return api.CreateUser201JSONResponse{Body: presentUser(publicid.Format(publicid.User, user.ID), user.Email, user.CreatedAt)}, nil
}

func (h *handlers) GetCurrentUser(ctx context.Context, _ api.GetCurrentUserRequestObject) (api.GetCurrentUserResponseObject, error) {
	user := currentUser(ctx)
	return api.GetCurrentUser200JSONResponse{Body: presentUser(publicid.Format(publicid.User, user.ID), user.Email, user.CreatedAt)}, nil
}

func (h *handlers) DeleteCurrentUser(ctx context.Context, request api.DeleteCurrentUserRequestObject) (api.DeleteCurrentUserResponseObject, error) {
	current := currentUser(ctx)
	succeeded, err := h.limiter.startLogin(ctx, current.Email)
	if err != nil {
		return nil, err
	}
	user, err := h.queries.FindUserByEmail(ctx, current.Email)
	// No user means that another request just deleted it, which is what this one asks for.
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if err == nil {
		matches, err := auth.VerifyPassword(request.Body.Password, user.PasswordHash)
		if err != nil {
			return nil, fmt.Errorf("verify password: %w", err)
		}
		if !matches {
			return nil, problem.New(problem.WrongPassword, "That password is wrong.")
		}
	}
	if err := succeeded(ctx); err != nil {
		return nil, err
	}
	if err := h.queries.DeleteUser(ctx, current.ID); err != nil {
		return nil, fmt.Errorf("delete user: %w", err)
	}
	return api.DeleteCurrentUser204Response{
		Headers: api.DeleteCurrentUser204ResponseHeaders{SetCookie: ptr(clearedSessionCookie().String())},
	}, nil
}

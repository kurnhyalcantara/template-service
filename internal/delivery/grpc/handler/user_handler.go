package handler

import (
	"context"
	"errors"

	userv1 "github.com/kurnhyalcantara/koer-base-protobuf/gen/go/user-service/v1"
	"github.com/koer/koer-module/pkg/logger"
	"github.com/koer/template-service/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UserHandler implements userv1.UserServiceServer.
type UserHandler struct {
	userv1.UnimplementedUserServiceServer
	uc  domain.UserUseCase
	log *logger.Logger
}

func NewUserHandler(uc domain.UserUseCase, log *logger.Logger) *UserHandler {
	return &UserHandler{uc: uc, log: log}
}

func (h *UserHandler) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.UserResponse, error) {
	user, err := h.uc.GetUser(ctx, req.Id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, status.Errorf(codes.NotFound, "user not found: %v", req.Id)
		}
		h.log.Error().Err(err).Str("user_id", req.Id).Msg("GetUser failed")
		return nil, status.Errorf(codes.Internal, "internal error")
	}
	return &userv1.UserResponse{
		User: toProto(user),
	}, nil
}

func (h *UserHandler) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.UserResponse, error) {
	user, err := h.uc.CreateUser(ctx, req.Email, req.Name, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return nil, status.Errorf(codes.AlreadyExists, "user already exists")
		}
		h.log.Error().Err(err).Str("email", req.Email).Msg("CreateUser failed")
		return nil, status.Errorf(codes.Internal, "internal error")
	}
	return &userv1.UserResponse{
		User: toProto(user),
	}, nil
}

func toProto(u *domain.User) *userv1.User {
	return &userv1.User{
		Id:    u.ID,
		Email: u.Email,
		Name:  u.Name,
	}
}

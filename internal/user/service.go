package user

import (
	"context"
	"errors"
	"strings"

	"github.com/hamdimuzakkiy/users-example/pkg/userspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateUser(ctx context.Context, req *userspb.CreateUserRequest) (*userspb.UserResponse, error) {
	if err := validateUser(req.Name, req.Email); err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, req.Name, req.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &userspb.UserResponse{User: user}, nil
}

func (s *Service) GetUser(ctx context.Context, req *userspb.GetUserRequest) (*userspb.UserResponse, error) {
	user, err := s.repo.Get(ctx, req.Id)
	if err != nil {
		return nil, rpcError(err)
	}
	return &userspb.UserResponse{User: user}, nil
}

func (s *Service) ListUsers(ctx context.Context, _ *userspb.ListUsersRequest) (*userspb.ListUsersResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &userspb.ListUsersResponse{Users: users}, nil
}

func (s *Service) UpdateUser(ctx context.Context, req *userspb.UpdateUserRequest) (*userspb.UserResponse, error) {
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	if err := validateUser(req.Name, req.Email); err != nil {
		return nil, err
	}

	user, err := s.repo.Update(ctx, req.Id, req.Name, req.Email)
	if err != nil {
		return nil, rpcError(err)
	}
	return &userspb.UserResponse{User: user}, nil
}

func (s *Service) DeleteUser(ctx context.Context, req *userspb.DeleteUserRequest) (*userspb.DeleteUserResponse, error) {
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if err := s.repo.Delete(ctx, req.Id); err != nil {
		return nil, rpcError(err)
	}
	return &userspb.DeleteUserResponse{Deleted: true}, nil
}

func validateUser(name, email string) error {
	if strings.TrimSpace(name) == "" {
		return status.Error(codes.InvalidArgument, "name is required")
	}
	if strings.TrimSpace(email) == "" {
		return status.Error(codes.InvalidArgument, "email is required")
	}
	return nil
}

func rpcError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.Internal, err.Error())
}

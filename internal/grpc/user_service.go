package grpc

import (
	"context"
	"time"

	"backend-service/api/grpc/pb"
	"backend-service/internal/repository"
	"backend-service/pkg/logger"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserService struct {
	pb.UnimplementedUserServiceServer
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {
	logger.GetLogger().WithFields(logrus.Fields{
		"name":  req.Name,
		"email": req.Email,
	}).Info("Creating user via gRPC")

	user := &repository.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := s.userRepo.Create(user); err != nil {
		logger.GetLogger().WithError(err).Error("Failed to create user via gRPC")
		return nil, status.Errorf(codes.Internal, "Failed to create user: %v", err)
	}

	return &pb.UserResponse{
		Id:        int32(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	logger.GetLogger().WithField("user_id", req.Id).Info("Getting user via gRPC")

	user, err := s.userRepo.GetByID(int(req.Id))
	if err != nil {
		logger.GetLogger().WithError(err).WithField("user_id", req.Id).Error("Failed to get user via gRPC")
		return nil, status.Errorf(codes.NotFound, "User not found: %v", err)
	}

	return &pb.UserResponse{
		Id:        int32(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	logger.GetLogger().WithField("user_id", req.Id).Info("Updating user via gRPC")

	user, err := s.userRepo.GetByID(int(req.Id))
	if err != nil {
		logger.GetLogger().WithError(err).WithField("user_id", req.Id).Error("User not found for update via gRPC")
		return nil, status.Errorf(codes.NotFound, "User not found: %v", err)
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	if err := s.userRepo.Update(user); err != nil {
		logger.GetLogger().WithError(err).WithField("user_id", req.Id).Error("Failed to update user via gRPC")
		return nil, status.Errorf(codes.Internal, "Failed to update user: %v", err)
	}

	return &pb.UserResponse{
		Id:        int32(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.Empty, error) {
	logger.GetLogger().WithField("user_id", req.Id).Info("Deleting user via gRPC")

	if err := s.userRepo.Delete(int(req.Id)); err != nil {
		logger.GetLogger().WithError(err).WithField("user_id", req.Id).Error("Failed to delete user via gRPC")
		return nil, status.Errorf(codes.NotFound, "User not found: %v", err)
	}

	return &pb.Empty{}, nil
}

func (s *UserService) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	logger.GetLogger().WithFields(logrus.Fields{
		"limit":  req.Limit,
		"offset": req.Offset,
	}).Info("Listing users via gRPC")

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	offset := int(req.Offset)
	if offset < 0 {
		offset = 0
	}

	users, err := s.userRepo.List(limit, offset)
	if err != nil {
		logger.GetLogger().WithError(err).Error("Failed to list users via gRPC")
		return nil, status.Errorf(codes.Internal, "Failed to list users: %v", err)
	}

	var userResponses []*pb.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, &pb.UserResponse{
			Id:        int32(user.ID),
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &pb.ListUsersResponse{
		Users:  userResponses,
		Limit:  int32(limit),
		Offset: int32(offset),
		Count:  int32(len(userResponses)),
	}, nil
}

package service

import (
	"context"
	"taskqueue/internal/auth"
	"taskqueue/internal/domain"
	"taskqueue/internal/repository"
)

type UserService struct {
	UserRepo *repository.UserRepo
}

func NewUserService(userRepo *repository.UserRepo) (userService *UserService) {
	return &UserService{UserRepo: userRepo}
}

func (userService *UserService) Register(ctx context.Context, userName, password string) (u *domain.User, e ErrorStatus) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, InternalError
	}
	user, err := userService.UserRepo.Create(ctx, userName, hash)
	if err != nil {
		return nil, UserNameAlreadyTaken
	}

	return user, Successful
}

func (userService *UserService) Login(ctx context.Context, userName string, password string, jwtSecret string) (token string, e ErrorStatus) {
	user, err := userService.UserRepo.GetByUsername(ctx, userName)
	if err != nil || !auth.CheckPassword(user.PasswordHash, password) {
		return "", InvalidCredentials
	}
	token, err = auth.GenerateToken(user.ID, user.Username, jwtSecret)
	if err != nil {
		return "", InternalError
	}
	return token, Successful
}

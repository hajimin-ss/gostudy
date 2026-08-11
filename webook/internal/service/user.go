package service

import (
	"context"
	"errors"

	"github.com/hajimin-ss/gostudy/webook/internal/domain"
	"github.com/hajimin-ss/gostudy/webook/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound          = repository.ErrUserNotFound
	ErrDuplicateEmail        = repository.ErrDuplicateEmail
	ErrInvalidUserOrPassword = errors.New("用户不存在或者密码不对")
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: *repo,
	}
}

// 不知道返回什么，error一定要返回
func (svc *UserService) Signup(ctx context.Context, u domain.User) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return svc.repo.Create(ctx, u)
}

func (svc *UserService) Login(ctx context.Context, email, password string) (domain.User, error) {
	//先找用户
	user, err := svc.repo.FindByEmail(ctx, email)
	//
	if err == repository.ErrUserNotFound {
		return domain.User{}, ErrInvalidUserOrPassword
	}
	if err != nil {
		return domain.User{}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		//debug日志
		return domain.User{}, ErrInvalidUserOrPassword
	}

	return user, nil
}
func (svc *UserService) Profile(ctx context.Context, id int64) (domain.User, error) {

	return svc.repo.FindById(ctx, id)
}

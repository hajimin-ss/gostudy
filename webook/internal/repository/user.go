package repository

import (
	"context"

	"github.com/hajimin-ss/gostudy/webook/internal/domain"
	"github.com/hajimin-ss/gostudy/webook/internal/repository/dao"
)

var (
	ErrDuplicateEmail = dao.ErrDuplicateEmail
	ErrUserNotFound   = dao.ErrRecordNotFound
)

type UserRepository struct {
	dao *dao.UserDAO
}

func NewUserRepository(userdao *dao.UserDAO) *UserRepository {
	return &UserRepository{
		dao: userdao,
	}
}
func (r *UserRepository) FindById(int64) {

}

func (r *UserRepository) FindByEmail(ctx context.Context, emial string) (domain.User, error) {
	user, err := r.dao.FindByEmail(ctx, emial)
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{
		Id:       user.Id,
		Email:    user.Email,
		Password: user.Password,
	}, err
}

func (r *UserRepository) Create(ctx context.Context, u domain.User) error {
	return r.dao.Insert(ctx, dao.User{
		Id:       u.Id,
		Email:    u.Email,
		Password: u.Password,
	})
}

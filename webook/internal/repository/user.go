package repository

import (
	"context"

	"github.com/hajimin-ss/gostudy/webook/internal/domain"
	"github.com/hajimin-ss/gostudy/webook/internal/repository/cache"
	"github.com/hajimin-ss/gostudy/webook/internal/repository/dao"
)

var (
	ErrDuplicateEmail = dao.ErrDuplicateEmail
	ErrUserNotFound   = dao.ErrRecordNotFound
)

type UserRepository struct {
	dao   *dao.UserDAO
	cache *cache.UserCache
}

func NewUserRepository(userdao *dao.UserDAO, userCache cache.UserCache) *UserRepository {
	return &UserRepository{
		dao:   userdao,
		cache: &userCache,
	}
}

// 只要err位nil，就认为缓存有数据
// 没有数据，返回一个特定的error
func (r *UserRepository) FindById(ctx context.Context, id int64) (domain.User, error) {
	u, err := r.cache.Get(ctx, id)
	if err == nil {
		//一定有数据
		return u, err
	}
	//没这个数据
	if err == ErrUserNotFound {
		//去数据库查
	}

	//这里怎么办？err == io.EOF
	//也有可能是redis整个都崩了？
	//redis崩了还去数据库加载？？
	//也可能是偶发性错误
	//要不要去数据库加载？
	//看起来不需要加载
	//好像也需要加载
	//选加载就兜底，万一redis真崩了，就要保护数据库。面试必须加载
	//加载数据库限流！！！redis崩了，用单机的内存限流
	//选不加载用户体验差一点
	ue, err := r.dao.FindById(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	u = domain.User{
		Id:       ue.Id,
		Email:    ue.Email,
		Password: ue.Password,
	}
	go func() {
		err = r.cache.Set(ctx, u)
		if err != nil {
			//这里怎么办，要不要返回error？？
			//return domain.User{}, err
			//这里直接打日志，塞不进去，那可能是redis崩了？或者网络崩了？所以更好就是打日志
		}
	}()
	return u, nil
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

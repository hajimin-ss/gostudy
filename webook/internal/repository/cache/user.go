package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hajimin-ss/gostudy/webook/internal/domain"
	"github.com/redis/go-redis/v9"
)

// A用到了B，B一定是接口
// A用到了B，B一定是A的字段
// A用到了B，A绝不初始化B，而是通过外部注入的方式
// 专属业务cache
var ErrKeyNotFound = redis.Nil

type UserCache struct {
	//这个redis可以是单机redis，也可以是集群redis
	client     redis.Cmdable
	expiration time.Duration
}

func NewUserCache(client redis.Cmdable) *UserCache {
	return &UserCache{
		client:     client,
		expiration: time.Minute * 15,
	}
}

// error为nil就一定认为缓存里有数据
// 否则返回一个特定的error
func (cache *UserCache) Get(ctx context.Context, id int64) (domain.User, error) {
	key := cache.key(id)
	result, err := cache.client.Get(ctx, key).Result()
	//如果数据不存在，这边就会返回redis.Nil
	if err != nil {
		return domain.User{}, err
	}
	var user domain.User
	err = json.Unmarshal([]byte(result), &user)
	if err != nil {
		return domain.User{}, err
	}
	return user, err
}
func (cache *UserCache) Set(ctx context.Context, u domain.User) error {
	//序列化转成json([]byte)
	val, err := json.Marshal(u)
	if err != nil {
		return err
	}
	return cache.client.Set(ctx, cache.key(u.Id), val, cache.expiration).Err()
}
func (cache *UserCache) key(uid int64) string {
	// user-info-
	// user.info.
	// user/info/
	// user_info_
	return fmt.Sprintf("user:info:%d", uid)
}

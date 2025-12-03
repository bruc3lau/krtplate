package data

import (
	"context"
	"encoding/json"
	"fmt"
	"krtplate/internal/biz"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo .
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) Save(ctx context.Context, u *biz.User) (*biz.User, error) {
	// Save to MySQL (mocked for now as we don't have migration)
	// In real world: r.data.db.Create(u)
	// Here we just simulate ID generation
	u.ID = time.Now().Unix()
	r.log.Infof("Saved user to DB: %v", u)
	return u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*biz.User, error) {
	// Try Redis first
	key := fmt.Sprintf("user:%d", id)
	val, err := r.data.rdb.Get(ctx, key).Result()
	if err == nil {
		var u biz.User
		if err := json.Unmarshal([]byte(val), &u); err == nil {
			return &u, nil
		}
	}

	// Fallback to DB (mocked)
	u := &biz.User{ID: id, Username: "mock_user", Email: "mock@example.com"}

	// Cache back to Redis
	if b, err := json.Marshal(u); err == nil {
		r.data.rdb.Set(ctx, key, b, time.Minute)
	}

	return u, nil
}

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/redis/go-redis/v9"
)

const lockTTL = 5 * time.Second

// unlockScript deletes the lock only if we still own it.
var unlockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0`)

// tryLock: got=true means we won. err means Redis is not working.
func tryLock(ctx context.Context, key string) (token string, got bool, err error) {
	b := make([]byte, 8)
	rand.Read(b)
	token = hex.EncodeToString(b)
	got, err = rdb.SetNX(ctx, "lock:"+key, token, lockTTL).Result()
	return token, got, err
}

func unlock(ctx context.Context, key, token string) {
	unlockScript.Run(ctx, rdb, []string{"lock:" + key}, token)
}

package timeline

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const Max = 800

type Store struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func New(db *pgxpool.Pool, rdb *redis.Client) *Store {
	return &Store{db: db, rdb: rdb}
}

// key is where a reder's timeline live in Redis.
func key(user int64) string {
	return "timeline:" + strconv.FormatInt(user, 10)
}

// Push adds a post to the timelines of the people who follow its author.
func (s *Store) Push(ctx context.Context, author, post int64) error {
	rows, _ := s.db.Query(ctx, `select follower_id from follows where followee_id = $1`, author)
	followers, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	pipe := s.rdb.Pipeline()
	for _, id := range followers {
		pipe.ZAdd(ctx, key(id), redis.Z{Score: float64(post), Member: post})
		pipe.ZRemRangeByRank(ctx, key(id), 0, -Max-1)
	}
	_, err = pipe.Exec(ctx)
	return err
}

// Page returns up to n post ids below cursor from a reader's feed, newest first.
func (s *Store) Page(ctx context.Context, user, cursor int64, n int) ([]int64, error) {
	var (
		below = redis.ZRangeArgs{
			Key: key(user), Start: "(" + strconv.FormatInt(cursor, 10), Stop: 0,
			ByScore: true, Rev: true, Count: int64(n),
		}
		ids []int64
	)
	err := s.rdb.ZRangeArgs(ctx, below).ScanSlice(&ids)
	return ids, err
}

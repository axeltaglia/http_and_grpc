package repository

import (
	domain2 "claude_server/internal/jobs/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

const cacheTTL = 60 * time.Second

type RedisRepository struct {
	redisClient *redis.Client
	db          domain2.Repository
}

type JobDTO struct {
	Id        int       `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func (r *RedisRepository) Create(ctx context.Context, job *domain2.Job) (*domain2.Job, error) {
	return r.db.Create(ctx, job)
}

func (r *RedisRepository) RetrieveByID(ctx context.Context, id int) (*domain2.Job, error) {
	result, err := r.redisClient.Get(ctx, fmt.Sprintf("job:%d", id)).Result()

	if err != nil {
		job, dbErr := r.db.RetrieveByID(ctx, id)
		if dbErr != nil {
			return nil, dbErr
		}
		if errors.Is(err, redis.Nil) {
			fmt.Printf("job:%d not found\n", id)
			jobDTO := JobDTO{}
			jobDTO.Id = job.GetID()
			statusJob := job.GetStatus()
			jobDTO.Status = statusJob.String()
			jobDTO.CreatedAt = job.GetCreatedAt()

			jsonJob, mErr := json.Marshal(jobDTO)
			if mErr != nil {
				log.Println(mErr)
			} else {
				_, sErr := r.redisClient.Set(ctx, fmt.Sprintf("job:%d", id), jsonJob, cacheTTL).Result()
				if sErr != nil {
					log.Println(sErr)
				}
			}
		} else {
			log.Println(err)
		}
		return job, nil
	}

	jobDTO := JobDTO{}
	err = json.Unmarshal([]byte(result), &jobDTO)
	if err != nil {
		return nil, err
	}
	job, rhErr := domain2.RehydrateJob(jobDTO.Id, jobDTO.Status, jobDTO.CreatedAt)
	if rhErr != nil {
		return nil, rhErr
	}
	return job, nil
}

func (r *RedisRepository) RetrieveAll(ctx context.Context) ([]*domain2.Job, error) {
	return r.db.RetrieveAll(ctx)
}

func (r *RedisRepository) Update(ctx context.Context, job *domain2.Job) (*domain2.Job, error) {
	job, dbErr := r.db.Update(ctx, job)
	if dbErr != nil {
		return nil, dbErr
	}

	jobDTO := JobDTO{}
	jobDTO.Id = job.GetID()
	statusJob := job.GetStatus()
	jobDTO.Status = statusJob.String()
	jobDTO.CreatedAt = job.GetCreatedAt()

	jsonJob, mErr := json.Marshal(jobDTO)
	if mErr == nil {
		_, sErr := r.redisClient.Set(ctx, fmt.Sprintf("job:%d", job.GetID()), jsonJob, cacheTTL).Result()
		if sErr != nil {
			log.Println(sErr)
		}
	} else {
		log.Println(mErr)
	}

	return job, nil
}

func NewRedisRepository(redis *redis.Client, db domain2.Repository) *RedisRepository {
	return &RedisRepository{
		redisClient: redis,
		db:          db,
	}
}

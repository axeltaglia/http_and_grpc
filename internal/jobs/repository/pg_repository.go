package repository

import (
	domain2 "claude_server/internal/jobs/domain"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type PgJobRepository struct {
	pool *pgxpool.Pool
}

func (r *PgJobRepository) Create(ctx context.Context, job *domain2.Job) (*domain2.Job, error) {
	var id int
	var createdAt time.Time
	status := job.GetStatus()
	err := r.pool.QueryRow(ctx, "INSERT INTO jobs (status) VALUES ($1) RETURNING id, created_at", status.String()).Scan(&id, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, err)
	}
	job.SetID(id)
	job.SetCreatedAt(createdAt)
	return job, nil
}

func (r *PgJobRepository) RetrieveByID(ctx context.Context, id int) (*domain2.Job, error) {
	var status string
	var createdAt time.Time

	err := r.pool.QueryRow(ctx, "SELECT status, created_at FROM jobs Where id = $1", id).Scan(&status, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", domain2.ErrJobNotFound, err)
		}
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, err)
	}

	job, err := domain2.RehydrateJob(id, status, createdAt)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, err)
	}

	return job, nil
}

func (r *PgJobRepository) RetrieveAll(ctx context.Context) ([]*domain2.Job, error) {
	rows, err := r.pool.Query(ctx, "SELECT id, status, created_at FROM jobs")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, err)
	}

	jobs := make([]*domain2.Job, 0)
	for rows.Next() {
		var id int
		var status string
		var createdAt time.Time
		rErr := rows.Scan(&id, &status, &createdAt)
		if rErr != nil {
			return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, rErr)
		}

		job, hErr := domain2.RehydrateJob(id, status, createdAt)
		if hErr != nil {
			return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, hErr)
		}
		jobs = append(jobs, job)
	}

	if rErr := rows.Err(); rErr != nil {
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, rErr)
	}

	return jobs, nil
}

func (r *PgJobRepository) Update(ctx context.Context, job *domain2.Job) (*domain2.Job, error) {
	s := job.GetStatus()
	tag, err := r.pool.Exec(ctx,
		"UPDATE jobs SET status=$1 WHERE id=$2",
		s.String(), job.GetID(),
	)
	if err != nil {
		if tag.RowsAffected() == 0 {
			return nil, domain2.ErrJobNotFound
		}
		return nil, fmt.Errorf("%w: %w", domain2.ErrRepositoryFailure, err)
	}

	return job, nil
}

func NewPgJobRepository(pool *pgxpool.Pool) *PgJobRepository {
	return &PgJobRepository{
		pool: pool,
	}
}

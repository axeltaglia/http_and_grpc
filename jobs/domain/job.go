package domain

import (
	"time"
)

type Job struct {
	id        int
	status    Status
	createdAt time.Time
}

func (j *Job) GetID() int              { return j.id }
func (j *Job) GetStatus() Status       { return j.status }
func (j *Job) GetCreatedAt() time.Time { return j.createdAt }

func (j *Job) SetID(counter int)                { j.id = counter }
func (j *Job) SetStatus(status Status)          { j.status = status }
func (j *Job) SetCreatedAt(createdAt time.Time) { j.createdAt = createdAt }

func RehydrateJob(id int, status string, createdAt time.Time) (*Job, error) {
	s, sErr := NewStatus(status)
	if sErr != nil {
		return nil, sErr
	}
	return &Job{
		id:        id,
		status:    s,
		createdAt: createdAt,
	}, nil
}

func NewJob(status Status) (*Job, error) {
	if !status.IsValid() {
		return nil, ErrInvalidStatus
	}
	return &Job{
		status: status,
	}, nil
}

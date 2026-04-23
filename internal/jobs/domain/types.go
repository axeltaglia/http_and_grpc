package domain

import "time"

type JobFields struct {
	Id        int
	Status    Status
	CreatedAt time.Time
}
type CreateJobOutput struct {
	JobFields
}

type RetrieveJobByIdOutput struct {
	JobFields
}

type RetrieveAllJobsOutput struct {
	Jobs []JobFields
}

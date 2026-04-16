package domain

import "errors"

var ErrInvalidStatus = errors.New("invalid job status")
var ErrJobNotFound = errors.New("jon not found")
var ErrRepositoryFailure = errors.New("repository failure")
var ErrJobInvalidData = errors.New("invalid job data")

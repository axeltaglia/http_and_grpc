package grpc

import (
	domain2 "claude_server/internal/jobs/domain"
	generated2 "claude_server/internal/jobs/grpc/generated"
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JobGrpcServer struct {
	generated2.UnimplementedJobServiceServer
	crtJobUc domain2.CreateJobUsecase
	rtrJobUc domain2.RetrieveJobByIdUsecase
}

func (s *JobGrpcServer) CreateJob(ctx context.Context, req *generated2.CreateJobRequest) (*generated2.CreateJobResponse, error) {
	newStatus, err := domain2.NewStatus(req.Status)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid status: %s", req.Status)
	}

	jobOutput, err := s.crtJobUc.Execute(ctx, newStatus)
	if err != nil {
		if errors.Is(err, domain2.ErrJobInvalidData) {
			return nil, status.Errorf(codes.InvalidArgument, "invalid status: %s", req.Status)
		}
		return nil, status.Errorf(codes.Internal, "Internal Server Error")
	}

	t := timestamppb.New(jobOutput.CreatedAt)

	resp := generated2.CreateJobResponse{
		Id:        int32(jobOutput.Id),
		Status:    jobOutput.Status.String(),
		CreatedAt: t,
	}

	return &resp, nil
}

func (s *JobGrpcServer) GetJob(ctx context.Context, req *generated2.GetJobRequest) (*generated2.GetJobResponse, error) {
	jobOutput, err := s.rtrJobUc.Execute(ctx, int(req.Id))
	if err != nil {
		if errors.Is(err, domain2.ErrJobNotFound) {
			return nil, status.Errorf(codes.NotFound, "Job not found: %d", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "Internal Server Error")
	}

	t := timestamppb.New(jobOutput.CreatedAt)
	resp := generated2.GetJobResponse{
		Id:        int32(jobOutput.Id),
		Status:    jobOutput.Status.String(),
		CreatedAt: t,
	}

	return &resp, nil
}

func NewJobGrpcServer(crtJobUc domain2.CreateJobUsecase, rtrJobUc domain2.RetrieveJobByIdUsecase) *JobGrpcServer {
	return &JobGrpcServer{
		crtJobUc: crtJobUc,
		rtrJobUc: rtrJobUc,
	}
}

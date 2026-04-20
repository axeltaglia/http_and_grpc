package grpc

import (
	"claude_server/jobs/domain"
	"claude_server/jobs/grpc/generated"
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JobGrpcServer struct {
	generated.UnimplementedJobServiceServer
	crtJobUc domain.CreateJobUsecase
	rtrJobUc domain.RetrieveJobByIdUsecase
}

func (s *JobGrpcServer) CreateJob(ctx context.Context, req *generated.CreateJobRequest) (*generated.CreateJobResponse, error) {
	newStatus, err := domain.NewStatus(req.Status)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid status: %s", req.Status)
	}

	jobOutput, err := s.crtJobUc.Execute(ctx, newStatus)
	if err != nil {
		if errors.Is(err, domain.ErrJobInvalidData) {
			return nil, status.Errorf(codes.InvalidArgument, "invalid status: %s", req.Status)
		}
		return nil, status.Errorf(codes.Internal, "Internal Server Error")
	}

	t := timestamppb.New(jobOutput.CreatedAt)

	resp := generated.CreateJobResponse{
		Id:        int32(jobOutput.Id),
		Status:    jobOutput.Status.String(),
		CreatedAt: t,
	}

	return &resp, nil
}

func (s *JobGrpcServer) GetJob(ctx context.Context, req *generated.GetJobRequest) (*generated.GetJobResponse, error) {
	jobOutput, err := s.rtrJobUc.Execute(ctx, int(req.Id))
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			return nil, status.Errorf(codes.NotFound, "Job not found: %d", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "Internal Server Error")
	}

	t := timestamppb.New(jobOutput.CreatedAt)
	resp := generated.GetJobResponse{
		Id:        int32(jobOutput.Id),
		Status:    jobOutput.Status.String(),
		CreatedAt: t,
	}

	return &resp, nil
}

func NewJobGrpcServer(crtJobUc domain.CreateJobUsecase, rtrJobUc domain.RetrieveJobByIdUsecase) *JobGrpcServer {
	return &JobGrpcServer{
		crtJobUc: crtJobUc,
		rtrJobUc: rtrJobUc,
	}
}

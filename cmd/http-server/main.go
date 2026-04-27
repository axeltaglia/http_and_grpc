package main

import (
	grpc2 "claude_server/internal/jobs/grpc"
	"claude_server/internal/jobs/grpc/generated"
	handlers2 "claude_server/internal/jobs/handlers"
	repository2 "claude_server/internal/jobs/repository"
	usecases2 "claude_server/internal/jobs/usecases"
	"claude_server/internal/server"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"os"
)

func main() {
	// DB connection
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", dbUser, dbPass, dbHost, dbPort, dbName)
	pool, pgErr := pgxpool.New(context.Background(), dbUrl)
	if pgErr != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", pgErr)
		os.Exit(1)
	}
	defer pool.Close()

	// Cache connection
	redisAddr := os.Getenv("REDIS_ADDR")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})
	defer rdb.Close()

	// wiring
	pgRepo := repository2.NewPgJobRepository(pool)
	cachedRepo := repository2.NewRedisRepository(rdb, pgRepo)

	createJobUsecase := usecases2.NewCreateJobUsecase(cachedRepo)
	retrieveJobUsecase := usecases2.NewRetrieveJobByIdUsecase(cachedRepo)
	retrieveAllUsecase := usecases2.NewRetrieveAllJobsUsecase(cachedRepo)
	updateJobUsecase := usecases2.NewUpdateJobUsecase(cachedRepo)

	createJobHandler := handlers2.NewCreateJobHandler(createJobUsecase)
	retrieveJobHandler := handlers2.NewRetrieveJobHandler(retrieveJobUsecase)
	retrieveAllJobsHandler := handlers2.NewRetrieveAllJobsHandler(retrieveAllUsecase)
	updateJobHandler := handlers2.NewUpdateJobHandler(updateJobUsecase)

	apiServer := server.NewApiServer(createJobHandler, retrieveJobHandler, retrieveAllJobsHandler, updateJobHandler)

	// gRPC server
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)
	generated.RegisterJobServiceServer(grpcServer, grpc2.NewJobGrpcServer(createJobUsecase, retrieveJobUsecase))

	go func() {
		if grpErr := grpcServer.Serve(lis); grpErr != nil {
			log.Fatalf("failed to serve: %v", grpErr)
		}
	}()

	// HTTP server
	fmt.Println("Running API server...")
	httpErr := apiServer.Run(":8080")
	if httpErr != nil {
		fmt.Printf("%v\n", httpErr)
		os.Exit(1)
	}
}

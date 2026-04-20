package main

import (
	grpc2 "claude_server/jobs/grpc"
	"claude_server/jobs/grpc/generated"
	"claude_server/jobs/handlers"
	"claude_server/jobs/repository"
	"claude_server/jobs/usecases"
	"claude_server/server"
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
	dbUrl := "postgres://user:pass@localhost:8666/jobsdb"
	pool, pgErr := pgxpool.New(context.Background(), dbUrl)
	if pgErr != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", pgErr)
		os.Exit(1)
	}
	defer pool.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	defer rdb.Close()
	pgRepo := repository.NewPgJobRepository(pool)
	cachedRepo := repository.NewRedisRepository(rdb, pgRepo)

	createJobUsecase := usecases.NewCreateJobUsecase(cachedRepo)
	retrieveJobUsecase := usecases.NewRetrieveJobByIdUsecase(cachedRepo)

	createJobHandler := handlers.NewCreateJobHandler(createJobUsecase)
	retrieveJobHandler := handlers.NewRetrieveJobHandler(retrieveJobUsecase)
	apiServer := server.NewApiServer(createJobHandler, retrieveJobHandler)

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

/*
func mainOriginal() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		var req JobRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		job := Job{
			ID:        getNextJobID(),
			Status:    req.Status,
			CreatedAt: time.Now(),
		}

		mJobs.Lock()
		jobs = append(jobs, job)
		mJobs.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(job)
	})

	mux.HandleFunc("GET /jobs", func(w http.ResponseWriter, r *http.Request) {
		mJobs.Lock()
		copyJobs := make([]Job, len(jobs))
		copy(copyJobs, jobs)
		mJobs.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(copyJobs)
	})

	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		job, err := GetJobByID(id)
		if err != nil {
			if errors.Is(err, ErrJobNotFound) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(job)
	})

	mux.HandleFunc("PATCH /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		var req JobRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		updatedJob, errUpdate := UpdateJobStatusByID(id, req.Status)
		if errUpdate != nil {
			if errors.Is(errUpdate, ErrJobNotFound) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updatedJob)
	})

	mux.HandleFunc("DELETE /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		errDel := DeleteJobByID(id)
		if errDel != nil {
			if errors.Is(errDel, ErrJobNotFound) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("server failed")
	}
}


*/

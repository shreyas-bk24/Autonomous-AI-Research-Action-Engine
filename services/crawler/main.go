// Package main implements the gRPC server for the Crawler service.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	pb "github.com/shreyas-bk24/Autonomous-AI-Research-Action-Engine/services/crawler/proto"
	"google.golang.org/grpc"
)

const (
	port           = ":50051"
	workerPoolSize = 10
)

// scrapeJob represents a single scrape task.
type scrapeJob struct {
	url    string
	result chan<- scrapeResult
}

// scrapeResult holds the outcome of a scrape job.
type scrapeResult struct {
	html       string
	statusCode int
	err        error
}

// workerPool manages a pool of goroutines for concurrent fetching.
type workerPool struct {
	jobs chan scrapeJob
	wg   sync.WaitGroup
}

// newWorkerPool creates and starts a worker pool with the given size.
func newWorkerPool(size int) *workerPool {
	wp := &workerPool{
		jobs: make(chan scrapeJob, size*2),
	}
	for i := 0; i < size; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
	return wp
}

// worker processes scrape jobs from the jobs channel.
func (wp *workerPool) worker(id int) {
	defer wp.wg.Done()
	client := &http.Client{Timeout: 30 * time.Second}

	for job := range wp.jobs {
		log.Printf("Worker %d: scraping %s", id, job.url)
		result := scrapeResult{}

		resp, err := client.Get(job.url)
		if err != nil {
			result.err = fmt.Errorf("failed to fetch %s: %w", job.url, err)
			job.result <- result
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			result.err = fmt.Errorf("failed to read body from %s: %w", job.url, err)
			job.result <- result
			continue
		}

		result.html = string(body)
		result.statusCode = resp.StatusCode
		job.result <- result
	}
}

// shutdown gracefully shuts down the worker pool.
func (wp *workerPool) shutdown() {
	close(wp.jobs)
	wp.wg.Wait()
}

// server implements the Scraper gRPC service.
type server struct {
	pb.UnimplementedScraperServer
	pool *workerPool
}

// Scrape handles a single scrape request via the worker pool.
func (s *server) Scrape(ctx context.Context, req *pb.ScrapeRequest) (*pb.ScrapeResponse, error) {
	resultCh := make(chan scrapeResult, 1)
	s.pool.jobs <- scrapeJob{
		url:    req.GetUrl(),
		result: resultCh,
	}

	select {
	case res := <-resultCh:
		if res.err != nil {
			return &pb.ScrapeResponse{
				Error: res.err.Error(),
			}, nil
		}
		return &pb.ScrapeResponse{
			Html:       res.html,
			StatusCode: int32(res.statusCode),
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", port, err)
	}

	pool := newWorkerPool(workerPoolSize)
	defer pool.shutdown()

	grpcServer := grpc.NewServer()
	pb.RegisterScraperServer(grpcServer, &server{pool: pool})

	log.Printf("Crawler gRPC server listening on %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

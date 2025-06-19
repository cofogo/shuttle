package engine

import (
	"context"
	"fmt"
	"sync"
)

// Run executes a workflow defined by a list of jobs.
// This function will block until all jobs are complete or a context is cancelled.
func (e *Engine) Run(ctx context.Context, jobs []Job) error {
	jobMap := make(map[string]*Job, len(jobs))
	depCounts := make(map[string]int, len(jobs))
	dependents := make(map[string][]string, len(jobs))

	// --- 1. Build the dependency graph ---
	for i, job := range jobs {
		if _, exists := jobMap[job.Name]; exists {
			return fmt.Errorf("job name is not unique: %s", job.Name)
		}
		jobMap[job.Name] = &jobs[i]
		depCounts[job.Name] = len(job.DependsOn)
		for _, depName := range job.DependsOn {
			dependents[depName] = append(dependents[depName], job.Name)
		}
	}

	var wg sync.WaitGroup
	// Mutex to protect the depCounts map, as multiple workers will access it.
	var mu sync.Mutex

	jobQueue := make(chan *Job, len(jobs))
	errCh := make(chan error, len(jobs))

	// --- 2. Start a pool of worker goroutines ---
	// The workers will listen on the jobQueue for work.
	for range e.Concurrency {
		go func() {
			for job := range jobQueue {
				e.logger.Printf("Starting job: %s", job.Name)
				if err := job.Action.Run(ctx); err != nil {
					e.logger.Printf("ERROR: Job '%s' failed: %v", job.Name, err)
					errCh <- err
					// We don't trigger dependents on failure
				} else {
					e.logger.Printf("Finished job: %s", job.Name)
					// This job is done, so we can trigger its dependents.
					mu.Lock()
					for _, dependentName := range dependents[job.Name] {
						depCounts[dependentName]--
						if depCounts[dependentName] == 0 {
							wg.Add(1) // Add to the waitgroup *before* sending to the queue.
							jobQueue <- jobMap[dependentName]
						}
					}
					mu.Unlock()
				}
				// Signal that this job has completed its lifecycle.
				wg.Done()
			}
		}()
	}

	// --- 3. Kick off the initial jobs ---
	// Find all jobs with no dependencies and add them to the queue.
	initialJobCount := 0
	for _, job := range jobs {
		if depCounts[job.Name] == 0 {
			initialJobCount++
			wg.Add(1) // Add to the waitgroup for each initial job.
			jobQueue <- jobMap[job.Name]
		}
	}

	if initialJobCount == 0 && len(jobs) > 0 {
		close(jobQueue)
		return fmt.Errorf("workflow has a cycle or no entry point; no jobs have zero dependencies")
	}

	// --- 4. Wait for all jobs to complete ---
	// This is the CRITICAL FIX. The main goroutine will block here until
	// the WaitGroup counter, which tracks all started jobs, becomes zero.
	wg.Wait()

	// Once all work is done, we can safely close the channels.
	close(jobQueue)
	close(errCh)

	if len(errCh) > 0 {
		return fmt.Errorf("workflow completed with %d error(s)", len(errCh))
	}

	e.logger.Println("Workflow finished successfully.")
	return nil
}

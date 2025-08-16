// Package workerpool implements Run function - a worker pool implementation, which supports:
//
// - up to `n` adjustable workers;
//
// - limit error up to `m` - pool stops after reaching the error limit;
//
// - panic protection for each worker - each panic counts as an error, worker continues processing.
package workerpool

import (
	"errors"
	"sync"
	"sync/atomic"
)

var (
	// ErrErrorsLimitExceeded is an error indicating that the limit of errors is exceeded.
	ErrErrorsLimitExceeded = errors.New("errors limit exceeded")
	// ErrNoWorkers is an error indicating that no workers were set.
	ErrNoWorkers = errors.New("no workers set")
	// ErrNoTasks is an error indicating that no tasks were set.
	ErrNoTasks = errors.New("no tasks set")
)

// Task is a function that is executed in a separate worker.
type Task func() error

type errorCounter struct {
	count int64
	m     int64
}

// IsExceeded checks if the number of errors exceeds the limit.
// Returns false if the number of errors is less than limit, true otherwise.
func (ec *errorCounter) isExceeded() bool {
	if ec.m <= 0 {
		return false
	}
	return atomic.LoadInt64(&ec.count) >= ec.m
}

// Run starts tasks in n goroutines and stops its work when receiving m errors from tasks.
// Values m <= 0 are treated as a scenario where all errors are ignored.
//
// Panics are gracefully handled, each of them is treated as a simple error.
//
// If no tasks are set or n <= 0 it returns ErrNoTasks or ErrNoWorkers respectively.
//
// It returns ErrErrorsLimitExceeded if the error limit is reached.
func Run(tasks []Task, n, m int) error {
	if len(tasks) == 0 {
		return ErrNoTasks
	}

	if n <= 0 {
		return ErrNoWorkers
	}

	wg := &sync.WaitGroup{}
	taskPool := make(chan Task)
	errCounter := &errorCounter{count: 0, m: int64(m)}

	// Starting workers.
	for range n {
		wg.Add(1)
		go worker(wg, taskPool, errCounter)
	}

	sentCount := 0
	for sentCount < len(tasks) && !errCounter.isExceeded() {
		select {
		case taskPool <- tasks[sentCount]:
			sentCount++
		default:
		}
	}

	close(taskPool)
	wg.Wait()

	if errCounter.isExceeded() {
		return ErrErrorsLimitExceeded
	}

	return nil
}

// worker takes tasks from the taskPool and executes them.
// The worker continues to work after any of the tasks panics.
// If the number of errors exceeds the limit, the worker stops working.
func worker(wg *sync.WaitGroup, taskPool <-chan Task, errCounter *errorCounter) {
	defer wg.Done()
	for task := range taskPool {
		// Ensuring that the worker continues to work after any of the tasks panics.
		func() {
			defer func() {
				if r := recover(); r != nil {
					atomic.AddInt64(&errCounter.count, 1)
				}
			}()
			if errCounter.isExceeded() {
				return
			}
			if res := task(); res != nil {
				atomic.AddInt64(&errCounter.count, 1)
			}
		}()
	}
}

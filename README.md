# workerpool

[![Go version](https://img.shields.io/badge/go-1.24.2+-blue.svg)](https://golang.org)
[![Go Reference](https://pkg.go.dev/badge/github.com/Averlex/workerpool.svg)](https://pkg.go.dev/github.com/Averlex/workerpool)
[![Go Report Card](https://goreportcard.com/badge/github.com/Averlex/workerpool)](https://goreportcard.com/report/github.com/Averlex/workerpool)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A resilient worker pool for Go that stops execution after a configurable number of errors. Supports panic recovery and concurrent task processing.

## Features

- ✅ Configurable number of workers (`n`)
- ✅ Stop execution after `m` errors (or ignore errors if `m <= 0`)
- ✅ Panic recovery: panics are treated as errors, workers continue
- ✅ Thread-safe

## Usage

```go
import "github.com/Averlex/workerpool"

tasks := []workerpool.Task{
    func() error { /* task 1 */ return nil },
    func() error { /* task 2 */ return errors.New("failed") },
    func() error { /* task 3 */ panic("oops") },
    // ...
}

// Run with 4 workers, stop after 2 errors.
err := workerpool.Run(tasks, 4, 2)
if err == workerpool.ErrErrorsLimitExceeded {
    log.Println("Stopped: too many errors")
}
```

## Interface

```go
type Task func() error

Run(tasks []Task, n, m int) error
```

- `Run(tasks []Task, n, m int) error`
  - `n`: number of concurrent workers.
  - `m`: maximum number of errors before stopping. If `m <= 0`, all errors are ignored.
- **Returns**:
- `nil` — all tasks completed successfully.
- `ErrNoTasks` — no tasks provided.
- `ErrNoWorkers` — `n <= 0`.
- `ErrErrorsLimitExceeded` — more than `m` errors occurred.

## Error Handling

- Each error returned by a task counts as one error.
- Each panic is recovered and also counts as one error.
- As soon as the error count exceeds `m`, no new tasks are started.

## Installation

```bash
go get github.com/Averlex/workerpool
```

# Concurrent Development Labs (Go)
Author: Terry Huynh

GitHub: https://github.com/krivyy/Go-Lab-Solutions

Each file also has a description and comments at the top explaining the code.

## How to run
`cd` into the lab folder and run `go run "<file>.go"`.

## Lab 1 - Set-up
Installed the Go tools and followed the tutorial on the Go website (no code to submit).

## Lab 2 - Go Concurrency Essentials (`Essentials Lab`)
- `Atomic/atomic.go` - goroutines add to a shared total using an atomic integer, so no updates are lost without needing a lock.
- `Mutex/mutex.go` - goroutines add to a shared total, with a mutex so only one updates it at a time.
- `Signal/signalling.go` - two goroutines finish Part A and wait for each other on an unbuffered channel before Part B.
- `Semaphore/semaphore.go` - a semaphore built from a buffered channel (init, acquire, release), letting at most 5 tasks run at once.
- `Collatz/sem-ex.go` - works out Collatz steps in parallel, using Go's semaphore package to limit how many workers run at once.

## Lab 3 - Simple Barrier
- `Barrier/barrier(2).go` - simple barrier where the last goroutine to arrive releases everyone, so no one starts Part B early.
- `Rendezvous/rendezvous.go` - barrier using a count, a mutex and a turnstile channel that the last goroutine to arrive opens.

## Lab 4 - Reusable Barrier
- `barrier2(1).go` - reusable barrier for a loop, using two channels so no goroutine can get a round ahead.
- `barrierStruct.go` - the same reusable barrier wrapped in a struct with a `wait()` method so it is easy to reuse.

Both files have their own `main`, so run them one at a time.

## Lab 5 - Dining Philosophers
- `dinPhil(1).go` - dining philosophers, where forks are channels of size 1 and a footman of 4 stops deadlock. Runs until stopped (Ctrl+C).

## Lab 6 - Producer-Consumer
- `Producer-Consumer.go` - producers and consumers share a buffered channel, waiting when it is full or empty.

## Lab 7 - Readers-Writer
- `readersWriter.go` - many readers can read at once, but a writer needs exclusive access to the shared data.

## Licence
GNU GPL v3 (see LICENSE)

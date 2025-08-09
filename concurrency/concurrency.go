package concurrency

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// GoRoutines are lightweight threads managed by the Go runtime.
// They allow functions to run concurrently.

func printNumbers() {
	for i := 1; i <= 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("%d", i)
	}
}

func printLetters() {
	for i := 'a'; i <= 'e'; i++ {
		time.Sleep(150 * time.Millisecond)
		fmt.Printf("%c", i)
	}
}

func MainFunction() {
	// Go keyword starts a new goroutine
	// Goroutines execute concurrently with other goroutines
	// The main function runs in its own goroutine
	// Program exits when the main goroutine completes(regardless of other goroutines)
	go printNumbers()
	go printLetters()

	time.Sleep(2 * time.Millisecond)
	fmt.Println("\nDone!")
}

// Channels provide a way for goroutines to communicate with each other and syncrhonize
// executution

func producer(ch chan int) {
	for i := 0; i < 5; i++ {
		fmt.Printf("Sending: %d\n", i)
		ch <- i // Send i to channel
		time.Sleep(100 * time.Millisecond)
	}
	close(ch) // Close the channel when done
}

func MainFunction2() {
	ch := make(chan int) // Create an unbuffered channel

	go producer(ch) // Start producer function in a goroutine

	// Recieve values from channel until it's closed
	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}

	fmt.Println("Channel closed, exiting.")
}

func MainFunction3() {
	// Buffered channel with capacity 3
	ch := make(chan int, 4)

	// Fill the buffer
	ch <- 1
	ch <- 2
	ch <- 3
	ch <- 4

	// This would block if the channel wasn't buffered
	// ch <- 4  // This would cause a deadlock

	fmt.Println(<-ch) // 1
	fmt.Println(<-ch) // 2
	fmt.Println(<-ch) // 3
	fmt.Println(<-ch) // 4
}

// WaitGroups
// It allows you to wait for a collection of goroutines to finish

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Decrements the counter when the function returns

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func MainFunction4() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // Increment the counter
		go worker(i, &wg)
	}

	// Wait for all goroutines to finish
	wg.Wait()
	fmt.Println("All workers completed")
}

// Mutexes
// They provide a way to protect shared resources from concurrent access

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	// c.mu.Lock()
	// defer c.mu.Unlock()

	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.value
}

func MainFunction5() {
	counter := Counter{}
	var wg sync.WaitGroup

	// Launch 1000 goroutines that increment the counter
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}

	wg.Wait()
	fmt.Printf("Final Counter value %d\n", counter.Value())
}

// Types of Mutexes

// Mutex: Standard Mutual exclusion lock
// RwMutex: readers-writer lock allowing multiple readers or one writer

type SafeMap struct {
	mu   sync.RWMutex
	data map[string]string
}

func (m *SafeMap) Get(key string) (string, bool) {
	m.mu.RLock() // Multiple readers can acquire RLock
	defer m.mu.RUnlock()

	val, ok := m.data[key]
	return val, ok
}

func (m *SafeMap) Set(key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.data[key] = value
}

// The 'select' statement lets a goroutine wait on multiple channel operations

func MainFunction6() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	// Send to ch1 after 1 second
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "one"
	}()

	// Send to ch1 after 2 seconds
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "two"
	}()

	// Use select to await both channels
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Receieved from ch1:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Receieved from ch2:", msg2)
		}
	}

	// Select with timeout
	for i := 0; i < 2; i++ {
		select {
		case res := <-ch1:
			fmt.Println("Receieved:", res)
		case <-time.After(1 * time.Second):
			fmt.Println("Timeout after one second")
		}
	}

}

// Context Package
// It provides a way to carry deadlines, cancellation signals, and other
// request-scoped values across API boundaries and between processes

func longRunningTask(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Task cancelled or timed out")
			return
		case <-time.After(500 * time.Millisecond):
			fmt.Println("Working...")
		}
	}
}

func MainFunction7() {
	// Create a context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()

	fmt.Println("Starting long running task...")
	go longRunningTask(ctx)

	// Wait for the task to finish or be cancelled
	time.Sleep(10 * time.Second)
	fmt.Println("Main function exiting")
}

// Different types of Contexts:
// context.Background: root context
// context.WithCancel(parent): cancellable context
// context.WithDeadline(parent, time): context that cancels at a specific time
// context.WithTimeout(parent, duration): context that cancels after a duration
// context.WithValue(parent, key, value): context with a key-value pair

// Advanced Patterns

// Worker Pool
// A common pattern for controlling concurrency and resource utilization

// Represents a concurrent worker that processes jobs
// Parameters:
//   - id: unique identifier for the worker
//   - jobs: receive-only channel from which the worker receives job IDs
//   - results: send-only channel to which the worker sends results
func jobWorker(id int, jobs <-chan int, results chan<- int) {
	// process jobs until jobs channel is closed
	for j := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, j)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished job %d", id, j)

		// Send the result (jobID * 2) to the results channel
		results <- j * 2
	}
}

func MainFunction8() {
	const numJobs = 10
	const numWorkers = 3

	// Create buffered channels for jobs and results
	jobs := make(chan int, numJobs)    // channel for distributing jobs
	results := make(chan int, numJobs) // channel for collecting results

	// Start worker goroutines
	// Each worker runs concurrently and processes job from the jobs channels
	for w := 1; w <= numWorkers; w++ {
		go jobWorker(w, jobs, results)
	}

	// Send all jobs to the jobs channel
	// Workers will pick these up as they become available
	for j := 1; j <= numJobs; j++ {
		jobs <- j // Send job ID to the jobs channel
	}
	// Close the jobs channel to signal to workers that no more jobs are coming
	close(jobs)

	// Collect results from all jobs
	// We expect exactly numJobs results since we sent numJobs jobs
	for a := 1; a <= numJobs; a++ {
		<-results // Receive and discard the result
	}
}

// Fan-Out, Fan-In
// Distribute work to multiple goroutines and then collect the results

// Creates a channel with generated values
func generator(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// Fan-in: combines multiple input channels into a single output channel

package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"
)

// Task represents a ride request, similar to the Task class in a Java implementation.
// In Go, we use structs to define custom data types.
type Task struct {
	ID   int
	Data string
}

// worker simulates a worker thread. It receives tasks from the `tasks` channel
// and sends the results to the `results` channel. The worker stops when the `tasks`
// channel is closed and all values have been received.
func worker(id int, wg *sync.WaitGroup, tasks <-chan Task, results chan<- string) {
	// Decrement the WaitGroup counter when the goroutine finishes.
	defer wg.Done()
	log.Printf("Worker %d started", id)

	for task := range tasks {
		log.Printf("Worker %d processing Task %d", id, task.ID)

		// Simulate the time taken to process the task.
		time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)

		// Format the result string and send it to the results channel.
		result := fmt.Sprintf("Worker %d processed Task %d with data: %s", id, task.ID, task.Data)
		results <- result
	}

	log.Printf("Worker %d stopped", id)
}

// resultWriter runs in its own goroutine to handle writing to the output file.
// This prevents race conditions that could occur if multiple workers tried to write
// to the same file concurrently.
func resultWriter(wg *sync.WaitGroup, outputFile string, results <-chan string) {
	defer wg.Done()

	// Create or truncate the output file.
	file, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Failed to create output file: %v", err)
	}
	defer file.Close() // Ensure the file is closed when the function returns.

	writer := bufio.NewWriter(file)
	defer writer.Flush() // Ensure all buffered data is written to the file.

	for result := range results {
		_, err := writer.WriteString(result + "\n")
		if err != nil {
			log.Printf("Error writing to file: %v", err)
		}
	}
}

func main() {
	// --- Configuration ---
	const numWorkers = 4
	const numTasks = 20
	const outputFile = "results.txt"

	log.Println("Starting the Ride Sharing System simulation.")

	// Channels provide a way for goroutines to communicate and synchronize.
	// We use buffered channels to prevent goroutines from blocking unnecessarily.
	tasks := make(chan Task, numTasks)
	results := make(chan string, numTasks)

	// A WaitGroup is used to wait for a group of goroutines to finish.
	var workerWg sync.WaitGroup
	var writerWg sync.WaitGroup

	// Start the result writer goroutine. It needs to be ready to receive
	// results before the workers start sending them.
	writerWg.Add(1)
	go resultWriter(&writerWg, outputFile, results)

	// Start the worker pool.
	for i := 1; i <= numWorkers; i++ {
		workerWg.Add(1) // Increment the counter for each new worker.
		go worker(i, &workerWg, tasks, results)
	}

	// Add tasks to the tasks channel (producer).
	log.Printf("Submitting %d tasks to the queue.", numTasks)
	for i := 1; i <= numTasks; i++ {
		tasks <- Task{ID: i, Data: fmt.Sprintf("RideRequest#%d", i)}
	}

	// Close the tasks channel to signal that no more tasks will be sent.
	// This allows the workers in the for...range loop to terminate gracefully.
	close(tasks)
	log.Println("All tasks submitted. Closing tasks channel.")

	// Wait for all worker goroutines to complete.
	workerWg.Wait()
	log.Println("All workers have finished.")

	// Once all workers are done, close the results channel.
	close(results)

	// Wait for the result writer to finish writing all results to the file.
	writerWg.Wait()

	log.Printf("Results successfully written to %s.", outputFile)
	log.Println("Ride Sharing System simulation finished.")
}

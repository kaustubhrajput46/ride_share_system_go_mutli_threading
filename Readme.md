# Go Ride-Sharing Simulation

## Description

This is a simple command-line application that simulates a ride-sharing system using Go's native concurrency features. The simulation demonstrates the producer-consumer pattern with a pool of workers processing tasks concurrently.

It uses **goroutines** for lightweight, concurrent workers and **channels** for safe communication and synchronization between them.

## How to Run

1.  Make sure you have Go installed on your system.
2.  Save the code as `main.go`.
3.  Open your terminal, navigate to the directory where you saved the file, and run the following command:

    ```sh
    go run main.go
    ```

4.  The application will run and log its progress to the console. When it's finished, a file named `results.txt` will be created in the same directory, containing the output from the workers.

## How It Works

*   The `main` function initializes and starts the simulation.
*   A "producer" goroutine generates a predefined number of tasks (ride requests) and sends them into a `tasks` channel.
*   A pool of "worker" goroutines receives these tasks from the `tasks` channel, simulates processing them, and sends the results to a `results` channel.
*   A dedicated "writer" goroutine listens on the `results` channel and writes each result to the `results.txt` file, which prevents race conditions during file I/O.
*   A `sync.WaitGroup` is used to ensure the `main` goroutine waits for all workers and the writer to finish before exiting.

## Configuration

You can adjust the simulation parameters by modifying the constants at the beginning of the `main` function in `main.go`:

*   `numWorkers`: The number of concurrent workers in the pool.
*   `numTasks`: The total number of tasks to be processed.
*   `outputFile`: The name of the file where results are saved.
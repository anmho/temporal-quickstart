package main

import (
	"log"

	"github.com/anmho/temporal-quickstart/greeting"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const (
	temporalServerHostPort = "localhost:7233"
	temporalTaskQueue = "my-task-queue"
)

func main() {
	// dial the temporal server and return a temporal client
	c, err := client.Dial(client.Options{
		HostPort:                   temporalServerHostPort,
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	// close the temporal client

	defer c.Close()
	// create a worker associated with a task queue

	w := worker.New(c, temporalTaskQueue, worker.Options{})

	// register workflows
	w.RegisterWorkflow(greeting.SayHelloWorkflow)
	// register activities
	w.RegisterActivity(greeting.Greet)

	// start the worker. it will now begin polling the server for work
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
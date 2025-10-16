package main

import (
	"context"
	"log"
	"os"

	"github.com/anmho/temporal-quickstart/greeting"
	"go.temporal.io/sdk/client"
)


func startHelloWorkflow(c client.Client) (client.WorkflowRun, error) {
	// create start workflow options
	opts := client.StartWorkflowOptions{
		ID:                                       "greeting-workflow",
		TaskQueue:                                "my-task-queue",
	}

	// 	workflow execution id
	we, err := c.ExecuteWorkflow(context.Background(), opts, greeting.SayHelloWorkflow, os.Args[1])

	if err != nil {
		return nil, err
	}
	log.Println("Started workflow", "Workflow ID", we.GetID(), "Run ID", we.GetRunID())
	return we, nil
}

func main() {
	// dial server
	c, err := client.Dial(client.Options{
		HostPort:                   "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create client")
	}
	// defer close
	defer c.Close()

	we, err := startHelloWorkflow(c)
	if err != nil {
		log.Fatalln("Unable to execute workflow")
	}

	var result string
	err = we.Get(context.Background(), &result)

	if err != nil {
		log.Fatalln("unable to get workflow result", err)
	}

	log.Println("workflow result", result)
}


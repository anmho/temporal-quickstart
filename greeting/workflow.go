package greeting

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

func SayHelloWorkflow(ctx workflow.Context, name string) (string, error) {
	// Add options
	opts := workflow.ActivityOptions{
		ScheduleToCloseTimeout: time.Second * 10,
	}

	ctx = workflow.WithActivityOptions(ctx, opts)
	// Begin the activity
	future := workflow.ExecuteActivity(ctx, Greet, name)

	// Block until activity completes
	var result string
	err := future.Get(ctx, &result)

	if err != nil {
		return "", err
	}

	return result, nil
}
package evaluator

import (
	"os/exec"
	"time"
)

type ExecutionReport struct {
	TestsPassed bool
	Output      string
	Duration    time.Duration
}

func RunValidationTests() (*ExecutionReport, error) {
	start := time.Now()

	cmd := exec.Command("go", "test", "./...", "-v")
	output, err := cmd.CombinedOutput()
	duration := time.Since(start)

	if err != nil {
		return &ExecutionReport{
			TestsPassed: false,
			Output:      string(output),
			Duration:    duration,
		}, nil
	}

	return &ExecutionReport{
		TestsPassed: true,
		Output:      string(output),
		Duration:    duration,
	}, nil
}

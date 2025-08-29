package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// NagiosStatus represents the status code of a check result.
type NagiosStatus int

// Constants for Nagios status codes.
const (
	StatusOK       NagiosStatus = 0
	StatusWarning  NagiosStatus = 1
	StatusCritical NagiosStatus = 2
	StatusUnknown  NagiosStatus = 3
)

// CheckResult holds the structured result of a script execution.
type CheckResult struct {
	Status   NagiosStatus
	Message  string
	PerfData string
}

// RunCommand executes an external command with a timeout and returns a structured CheckResult.
// It parses the command string, handles execution, and interprets the output and exit code.
func RunCommand(command string, timeout time.Duration) (*CheckResult, error) {
	if strings.TrimSpace(command) == "" {
		return &CheckResult{
			Status:  StatusUnknown,
			Message: "Empty command string provided.",
		}, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Note: This simple parsing won't handle arguments with spaces correctly.
	// A more robust solution (e.g., a shell-like parser) might be needed later.
	parts := strings.Fields(command)
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)

	output, err := cmd.CombinedOutput()

	result := &CheckResult{
		Message: strings.TrimSpace(string(output)),
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusUnknown
		result.Message = fmt.Sprintf("Command timed out after %s", timeout)
		return result, nil
	}

	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			// The command ran and returned a non-zero exit code.
			// This is the expected way to get a status from a Nagios check.
			exitCode := exitError.ExitCode()
			if exitCode > int(StatusUnknown) || exitCode < int(StatusOK) {
				result.Status = StatusUnknown
			} else {
				result.Status = NagiosStatus(exitCode)
			}
		} else {
			// The command could not be executed (e.g., not found).
			result.Status = StatusUnknown
			result.Message = fmt.Sprintf("Failed to execute command '%s': %s", command, err)
			return result, nil
		}
	} else {
		result.Status = StatusOK
	}

	// Parse message and performance data (separated by a pipe).
	if pipeIndex := strings.Index(result.Message, "|"); pipeIndex != -1 {
		result.PerfData = strings.TrimSpace(result.Message[pipeIndex+1:])
		result.Message = strings.TrimSpace(result.Message[:pipeIndex])
	}

	return result, nil
}

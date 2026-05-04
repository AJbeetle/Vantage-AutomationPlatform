package analyzer

import (
	"fmt"
	"strings"

	"automation-platform/internal/models"
)

// AnalyzeFailure is a simple heuristic engine for the MVP.
// It parses raw log output to deduce why a script failed.
func AnalyzeFailure(runID string, logs string, exitCode int) *models.FailureReport {
	report := &models.FailureReport{
		RunID: runID,
	}

	lines := strings.Split(logs, "\n")

	// Heuristic 1: Look for standard Python/Bash error patterns
	var stackTrace []string
	var errorType string
	var plainSummary string
	var failedAtLine int

	inTrace := false
	for i, line := range lines {
		lowerLine := strings.ToLower(line)
		
		// Very naive python traceback detection
		if strings.Contains(line, "Traceback (most recent call last):") {
			inTrace = true
			stackTrace = append(stackTrace, line)
			continue
		}

		if inTrace {
			stackTrace = append(stackTrace, line)
			if !strings.HasPrefix(line, "  ") && i > 0 && strings.Contains(line, ":") {
				// Last line of traceback usually contains the ErrorType: Message
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					errorType = strings.TrimSpace(parts[0])
					plainSummary = "The script crashed with a " + errorType + ": " + strings.TrimSpace(parts[1])
				}
				inTrace = false
			}
			continue
		}

		// Fallback Bash/Go/General errors
		if strings.Contains(lowerLine, "error:") || strings.Contains(lowerLine, "fatal:") || strings.Contains(lowerLine, "panic:") {
			stackTrace = append(stackTrace, line)
			errorType = "Execution Error"
			plainSummary = "The script encountered an error: " + strings.TrimSpace(line)
		}
	}

	// Default if no patterns matched
	if len(stackTrace) == 0 {
		errorType = "Unknown Error"
		plainSummary = fmt.Sprintf("The script exited with code %d but no recognizable error patterns were found in the logs.", exitCode)
		
		// Grab last 5 lines as technical summary
		start := len(lines) - 5
		if start < 0 {
			start = 0
		}
		stackTrace = lines[start:]
	}

	report.TechnicalSummary = strings.Join(stackTrace, "\n")
	report.PlainSummary = plainSummary
	report.ErrorType = &errorType
	if failedAtLine > 0 {
		report.FailedAtLine = &failedAtLine
	}

	return report
}

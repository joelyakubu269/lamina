package learning

import (
	"errors"
	"fmt"
	"sort"
)

// CheckResult summarizes the answers recorded for one pre-check or check.
type CheckResult struct {
	CheckNo  int
	Stage    string
	Total    int
	Correct  int
	Accuracy float64
	Passed   bool
}

// EvaluateChecks summarizes each check number represented in the attempt history.
func EvaluateChecks(settings Settings, attempts []Attempt) ([]CheckResult, error) {
	results := make([]CheckResult, 0)
	if !(settings.PassRatio > 0 && settings.PassRatio <= 1) {
		return results, errors.New("pass_ratio must be greater than 0 and at most 1")
	}

	byCheck := make(map[int]*CheckResult)
	seenAttemptIDs := make(map[string]struct{}, len(attempts))
	for _, attempt := range attempts {
		if err := validateAttempt(attempt); err != nil {
			return make([]CheckResult, 0), err
		}
		if attempt.Stage == "pre_check" {
			if attempt.CheckNo != 0 {
				return make([]CheckResult, 0), fmt.Errorf("pre-check attempt %q has check number %d, want 0", attempt.AttemptID, attempt.CheckNo)
			}
		} else if attempt.CheckNo < 1 {
			return make([]CheckResult, 0), fmt.Errorf("check attempt %q has invalid check number %d", attempt.AttemptID, attempt.CheckNo)
		}

		if _, duplicate := seenAttemptIDs[attempt.AttemptID]; duplicate {
			continue
		}
		seenAttemptIDs[attempt.AttemptID] = struct{}{}

		result, exists := byCheck[attempt.CheckNo]
		if !exists {
			result = &CheckResult{CheckNo: attempt.CheckNo, Stage: attempt.Stage}
			byCheck[attempt.CheckNo] = result
		}
		result.Total++
		if attempt.Correct {
			result.Correct++
		}
	}

	checkNumbers := make([]int, 0, len(byCheck))
	for checkNo := range byCheck {
		checkNumbers = append(checkNumbers, checkNo)
	}
	sort.Ints(checkNumbers)
	for _, checkNo := range checkNumbers {
		result := byCheck[checkNo]
		result.Accuracy = float64(result.Correct) / float64(result.Total)
		result.Passed = checkNo != 0 && result.Accuracy >= settings.PassRatio
		results = append(results, *result)
	}

	return results, nil
}

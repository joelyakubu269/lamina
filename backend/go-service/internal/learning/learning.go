package learning

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"
)

// Attempt is one recorded answer in a pupil's topic history.
type Attempt struct {
	AttemptID  string    `json:"attempt_id"`
	QuestionID string    `json:"question_id"`
	Stage      string    `json:"stage"`
	CheckNo    int       `json:"check_no"`
	Correct    bool      `json:"correct"`
	Tag        *string   `json:"tag"`
	AnswerMS   int       `json:"answer_ms"`
	At         time.Time `json:"at"`
}

// Settings contains the thresholds used to identify a pattern.
type Settings struct {
	PatternMinRepeats           int     `json:"pattern_min_repeats"`
	PatternMinDistinctQuestions int     `json:"pattern_min_distinct_questions"`
	PassRatio                   float64 `json:"pass_ratio"`
	QuestionsPerPreCheck        int     `json:"questions_per_pre_check"`
	QuestionsPerCheck           int     `json:"questions_per_check"`
	MaxFailedChecks             int     `json:"max_failed_checks"`
	ChecksAfterTargetedHelp     int     `json:"checks_after_targeted_help"`
}

// Pattern summarizes one misconception tag that meets both thresholds.
type Pattern struct {
	Tag               string    `json:"tag"`
	Count             int       `json:"count"`
	DistinctQuestions int       `json:"distinct_questions"`
	LastSeen          time.Time `json:"last_seen"`
}

// LoadSettings reads and validates the pattern thresholds from a JSON file.
func LoadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var settings Settings
	if err := decoder.Decode(&settings); err != nil {
		return Settings{}, fmt.Errorf("decode settings: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return Settings{}, errors.New("decode settings: multiple JSON values")
		}
		return Settings{}, fmt.Errorf("decode settings: %w", err)
	}
	if err := validateSettings(settings); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

// DetectPatterns counts tagged wrong answers and returns every tag that meets
// the configured repeat and distinct-question thresholds.
func DetectPatterns(settings Settings, attempts []Attempt) ([]Pattern, error) {
	patterns := make([]Pattern, 0)
	if err := validateSettings(settings); err != nil {
		return patterns, err
	}

	type tagCounts struct {
		pattern   Pattern
		questions map[string]struct{}
	}

	byTag := make(map[string]*tagCounts)
	ordered := make([]*tagCounts, 0)
	seenAttemptIDs := make(map[string]struct{}, len(attempts))

	for _, attempt := range attempts {
		if err := validateAttempt(attempt); err != nil {
			return make([]Pattern, 0), err
		}

		if _, duplicate := seenAttemptIDs[attempt.AttemptID]; duplicate {
			continue
		}
		seenAttemptIDs[attempt.AttemptID] = struct{}{}

		if attempt.Correct || attempt.Tag == nil || *attempt.Tag == "" {
			continue
		}

		tag := *attempt.Tag
		counts, exists := byTag[tag]
		if !exists {
			counts = &tagCounts{
				pattern: Pattern{
					Tag:      tag,
					LastSeen: attempt.At,
				},
				questions: make(map[string]struct{}),
			}
			byTag[tag] = counts
			ordered = append(ordered, counts)
		}

		counts.pattern.Count++
		counts.questions[attempt.QuestionID] = struct{}{}
		if attempt.At.After(counts.pattern.LastSeen) {
			counts.pattern.LastSeen = attempt.At
		}
	}

	for _, counts := range ordered {
		counts.pattern.DistinctQuestions = len(counts.questions)
		if counts.pattern.Count >= settings.PatternMinRepeats &&
			counts.pattern.DistinctQuestions >= settings.PatternMinDistinctQuestions {
			patterns = append(patterns, counts.pattern)
		}
	}

	sort.SliceStable(patterns, func(i, j int) bool {
		if patterns[i].Count != patterns[j].Count {
			return patterns[i].Count > patterns[j].Count
		}
		if !patterns[i].LastSeen.Equal(patterns[j].LastSeen) {
			return patterns[i].LastSeen.After(patterns[j].LastSeen)
		}
		return patterns[i].Tag < patterns[j].Tag
	})

	return patterns, nil
}

func validateSettings(settings Settings) error {
	if settings.PatternMinRepeats < 1 {
		return errors.New("pattern_min_repeats must be at least 1")
	}
	if settings.PatternMinDistinctQuestions < 1 {
		return errors.New("pattern_min_distinct_questions must be at least 1")
	}
	return nil
}

func validateAttempt(attempt Attempt) error {
	if attempt.AttemptID == "" {
		return errors.New("attempt has no attempt ID")
	}
	if attempt.Stage != "pre_check" && attempt.Stage != "check" {
		return fmt.Errorf("attempt %q has unknown stage %q", attempt.AttemptID, attempt.Stage)
	}
	if attempt.QuestionID == "" {
		return fmt.Errorf("attempt %q has no question ID", attempt.AttemptID)
	}
	return nil
}

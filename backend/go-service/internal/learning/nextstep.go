package learning

import (
	"errors"
	"fmt"
	"time"
)

// EventKind identifies a lesson or targeted help delivery.
const (
	EventLessonDelivered       = "lesson_delivered"
	EventTargetedHelpDelivered = "targeted_help_delivered"
)

// Action identifies the next learning step.
const (
	ActionPreCheck     = "pre_check"
	ActionLesson       = "lesson"
	ActionCheck        = "check"
	ActionTargetedHelp = "targeted_help"
	ActionMoveOn       = "move_on"
	ActionFlagTeacher  = "flag_teacher"
)

// FlagKind identifies why the teacher should be notified.
const (
	FlagKindPattern        = "pattern"
	FlagKindNoClearPattern = "no_clear_pattern"
)

// Event records that a lesson or targeted help item was delivered.
type Event struct {
	EventID       string    `json:"event_id"`
	Kind          string    `json:"kind"`
	Tag           string    `json:"tag"`
	BeforeCheckNo int       `json:"before_check_no"`
	At            time.Time `json:"at"`
}

// Step describes the next action and includes evidence when a teacher is flagged.
type Step struct {
	Action           string
	CheckNo          int
	Tag              string
	Retry            bool
	FlagKind         string
	Patterns         []Pattern
	CheckResults     []CheckResult
	TargetedHelpTags []string
}

// NextStep chooses the next action from the pupil's complete attempt and event history.
func NextStep(settings Settings, attempts []Attempt, events []Event) (Step, error) {
	if settings.QuestionsPerPreCheck < 1 {
		return Step{}, errors.New("questions_per_pre_check must be at least 1")
	}
	if settings.QuestionsPerCheck < 1 {
		return Step{}, errors.New("questions_per_check must be at least 1")
	}
	if settings.MaxFailedChecks < 1 {
		return Step{}, errors.New("max_failed_checks must be at least 1")
	}
	if settings.ChecksAfterTargetedHelp < 1 {
		return Step{}, errors.New("checks_after_targeted_help must be at least 1")
	}

	uniqueEvents := make([]Event, 0, len(events))
	seenEventIDs := make(map[string]struct{}, len(events))
	for _, event := range events {
		if err := validateEvent(event); err != nil {
			return Step{}, err
		}
		if _, duplicate := seenEventIDs[event.EventID]; duplicate {
			continue
		}
		seenEventIDs[event.EventID] = struct{}{}
		uniqueEvents = append(uniqueEvents, event)
	}

	patterns, err := DetectPatterns(settings, attempts)
	if err != nil {
		return Step{}, err
	}
	checkResults, err := EvaluateChecks(settings, attempts)
	if err != nil {
		return Step{}, err
	}

	preCheck, hasPreCheck := findCheckResult(checkResults, 0)
	if !hasPreCheck || preCheck.Total < settings.QuestionsPerPreCheck {
		return Step{Action: ActionPreCheck, CheckNo: 0}, nil
	}

	lessonDelivered := false
	for _, event := range uniqueEvents {
		if event.Kind == EventLessonDelivered {
			lessonDelivered = true
			break
		}
	}
	if !lessonDelivered {
		return Step{Action: ActionLesson}, nil
	}

	var lastCheck CheckResult
	hasCheck := false
	for _, result := range checkResults {
		if result.CheckNo > 0 && (!hasCheck || result.CheckNo > lastCheck.CheckNo) {
			lastCheck = result
			hasCheck = true
		}
	}
	if !hasCheck {
		return Step{Action: ActionCheck, CheckNo: 1}, nil
	}
	if lastCheck.Total < settings.QuestionsPerCheck {
		return Step{Action: ActionCheck, CheckNo: lastCheck.CheckNo}, nil
	}
	if lastCheck.Passed {
		return Step{Action: ActionMoveOn}, nil
	}

	if len(patterns) > 0 {
		targetTag := patterns[0].Tag
		helpEvent, hasHelp := findTargetedHelp(uniqueEvents, targetTag)
		if !hasHelp {
			return Step{Action: ActionTargetedHelp, CheckNo: lastCheck.CheckNo + 1, Tag: targetTag}, nil
		}

		checksAfterHelp := 0
		for _, result := range checkResults {
			if result.CheckNo >= helpEvent.BeforeCheckNo && result.CheckNo > 0 && result.Total >= settings.QuestionsPerCheck {
				checksAfterHelp++
			}
		}
		if checksAfterHelp >= settings.ChecksAfterTargetedHelp {
			return flagStep(FlagKindPattern, patterns, checkResults, uniqueEvents), nil
		}
		return Step{Action: ActionCheck, CheckNo: lastCheck.CheckNo + 1}, nil
	}

	failedChecks := 0
	for _, result := range checkResults {
		if result.CheckNo > 0 && result.Total >= settings.QuestionsPerCheck && !result.Passed {
			failedChecks++
		}
	}
	if failedChecks >= settings.MaxFailedChecks {
		return flagStep(FlagKindNoClearPattern, patterns, checkResults, uniqueEvents), nil
	}
	return Step{Action: ActionCheck, CheckNo: lastCheck.CheckNo + 1, Retry: true}, nil
}

func validateEvent(event Event) error {
	if event.EventID == "" {
		return errors.New("event has no event ID")
	}
	if event.Kind != EventLessonDelivered && event.Kind != EventTargetedHelpDelivered {
		return fmt.Errorf("event %q has unknown kind %q", event.EventID, event.Kind)
	}
	if event.Kind == EventTargetedHelpDelivered && event.Tag == "" {
		return fmt.Errorf("targeted help event %q has no tag", event.EventID)
	}
	if event.BeforeCheckNo < 1 {
		return fmt.Errorf("event %q has before_check_no below 1", event.EventID)
	}
	return nil
}

func findCheckResult(results []CheckResult, checkNo int) (CheckResult, bool) {
	for _, result := range results {
		if result.CheckNo == checkNo {
			return result, true
		}
	}
	return CheckResult{}, false
}

func findTargetedHelp(events []Event, tag string) (Event, bool) {
	for _, event := range events {
		if event.Kind == EventTargetedHelpDelivered && event.Tag == tag {
			return event, true
		}
	}
	return Event{}, false
}

func flagStep(kind string, patterns []Pattern, checkResults []CheckResult, events []Event) Step {
	tags := make([]string, 0)
	seenTags := make(map[string]struct{})
	for _, event := range events {
		if event.Kind != EventTargetedHelpDelivered {
			continue
		}
		if _, duplicate := seenTags[event.Tag]; duplicate {
			continue
		}
		seenTags[event.Tag] = struct{}{}
		tags = append(tags, event.Tag)
	}
	return Step{
		Action:           ActionFlagTeacher,
		FlagKind:         kind,
		Patterns:         append([]Pattern(nil), patterns...),
		CheckResults:     append([]CheckResult(nil), checkResults...),
		TargetedHelpTags: tags,
	}
}

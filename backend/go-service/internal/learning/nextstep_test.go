package learning

import (
	"reflect"
	"testing"
)

func nextStepTestSettings() Settings {
	return Settings{
		PatternMinRepeats:           3,
		PatternMinDistinctQuestions: 2,
		PassRatio:                   0.8,
		QuestionsPerPreCheck:        5,
		QuestionsPerCheck:           5,
		MaxFailedChecks:             2,
		ChecksAfterTargetedHelp:     1,
	}
}

func nextStepTestAttempt(id, questionID, stage string, checkNo int, correct bool, tag string) Attempt {
	var tagPointer *string
	if tag != "" {
		tagPointer = &tag
	}
	return Attempt{
		AttemptID:  id,
		QuestionID: questionID,
		Stage:      stage,
		CheckNo:    checkNo,
		Correct:    correct,
		Tag:        tagPointer,
	}
}

func nextStepTestAnswers(prefix, stage string, checkNo int, correct int) []Attempt {
	attempts := make([]Attempt, 0, 5)
	for i := 0; i < 5; i++ {
		attempts = append(attempts, nextStepTestAttempt(
			prefix+string(rune('a'+i)), prefix+"q"+string(rune('1'+i)), stage, checkNo, i < correct, "",
		))
	}
	return attempts
}

func nextStepTestEvent(id, kind, tag string, beforeCheckNo int) Event {
	return Event{EventID: id, Kind: kind, Tag: tag, BeforeCheckNo: beforeCheckNo}
}

func TestNextStepRule1PreCheckMissingOrIncomplete(t *testing.T) {
	settings := nextStepTestSettings()
	tests := []struct {
		name     string
		attempts []Attempt
	}{
		{name: "no attempts", attempts: nil},
		{name: "half-finished pre-check", attempts: nextStepTestAnswers("r1", "pre_check", 0, 2)[:2]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step, err := NextStep(settings, tt.attempts, nil)
			if err != nil {
				t.Fatalf("NextStep() error = %v", err)
			}
			if step.Action != ActionPreCheck || step.CheckNo != 0 {
				t.Errorf("NextStep() = %#v, want pre_check at check 0", step)
			}
		})
	}
}

func TestNextStepRule2CompletePreCheckLeadsToLesson(t *testing.T) {
	settings := nextStepTestSettings()
	tests := []struct {
		name     string
		attempts []Attempt
	}{
		{
			name:     "complete pre-check without lesson event",
			attempts: nextStepTestAnswers("r2a", "pre_check", 0, 2),
		},
		{
			name:     "perfect pre-check does not skip lesson",
			attempts: nextStepTestAnswers("r2b", "pre_check", 0, 5),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step, err := NextStep(settings, tt.attempts, nil)
			if err != nil {
				t.Fatalf("NextStep() error = %v", err)
			}
			if step.Action != ActionLesson {
				t.Errorf("Action = %q, want %q", step.Action, ActionLesson)
			}
		})
	}
}

func TestNextStepRule3LessonDeliveredStartsCheck1(t *testing.T) {
	attempts := nextStepTestAnswers("r3", "pre_check", 0, 3)
	events := []Event{nextStepTestEvent("lesson-1", EventLessonDelivered, "", 1)}
	step, err := NextStep(nextStepTestSettings(), attempts, events)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionCheck || step.CheckNo != 1 {
		t.Errorf("NextStep() = %#v, want check 1", step)
	}
}

func TestNextStepRule4IncompleteCheckIsNotJudged(t *testing.T) {
	attempts := nextStepTestAnswers("r4pre", "pre_check", 0, 2)
	attempts = append(attempts, nextStepTestAnswers("r4c1", "check", 1, 0)[:3]...)
	events := []Event{nextStepTestEvent("lesson-r4", EventLessonDelivered, "", 1)}
	step, err := NextStep(nextStepTestSettings(), attempts, events)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionCheck || step.CheckNo != 1 || step.Action == ActionMoveOn || step.Action == ActionFlagTeacher {
		t.Errorf("NextStep() = %#v, want check 1 for incomplete check", step)
	}
}

func TestNextStepRule5PassedCheckMovesOn(t *testing.T) {
	attempts := nextStepTestAnswers("r5pre", "pre_check", 0, 2)
	attempts = append(attempts, nextStepTestAnswers("r5c1", "check", 1, 4)...)
	events := []Event{nextStepTestEvent("lesson-r5", EventLessonDelivered, "", 1)}
	step, err := NextStep(nextStepTestSettings(), attempts, events)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionMoveOn {
		t.Errorf("Action = %q, want %q", step.Action, ActionMoveOn)
	}
}

func TestNextStepRule6PatternHelpAndFollowUp(t *testing.T) {
	settings := nextStepTestSettings()
	attempts := nextStepTestAnswers("r6pre", "pre_check", 0, 2)
	attempts = append(attempts,
		nextStepTestAttempt("r6p1", "r6q1", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("r6p2", "r6q2", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("r6p3", "r6q3", "pre_check", 0, false, "tag_a"),
	)
	attempts = append(attempts, nextStepTestAnswers("r6c1", "check", 1, 2)...)
	events := []Event{nextStepTestEvent("lesson-r6", EventLessonDelivered, "", 1)}

	t.Run("no help event requests targeted help for top tag and check 2", func(t *testing.T) {
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionTargetedHelp || step.Tag != "tag_a" || step.CheckNo != 2 {
			t.Errorf("NextStep() = %#v, want targeted_help tag_a before check 2", step)
		}
	})

	helpEvents := append(append([]Event(nil), events...), nextStepTestEvent("help-r6", EventTargetedHelpDelivered, "tag_a", 2))
	t.Run("help event with no later check requests check 2", func(t *testing.T) {
		step, err := NextStep(settings, attempts, helpEvents)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 2 {
			t.Errorf("NextStep() = %#v, want check 2", step)
		}
	})

	failedCheck2 := append(append([]Attempt(nil), attempts...), nextStepTestAnswers("r6c2", "check", 2, 2)...)
	t.Run("failed check 2 after targeted help flags pattern", func(t *testing.T) {
		step, err := NextStep(settings, failedCheck2, helpEvents)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindPattern {
			t.Errorf("NextStep() = %#v, want pattern flag", step)
		}
	})

	t.Run("check 3 passed after help permits moving on", func(t *testing.T) {
		settingsWithTwoChecks := settings
		settingsWithTwoChecks.ChecksAfterTargetedHelp = 2
		attemptsThroughCheck3 := append(append([]Attempt(nil), failedCheck2...), nextStepTestAnswers("r6c3", "check", 3, 4)...)
		step, err := NextStep(settingsWithTwoChecks, attemptsThroughCheck3, helpEvents)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionMoveOn {
			t.Errorf("Action = %q, want %q", step.Action, ActionMoveOn)
		}
	})
}

func TestNextStepRule7NoPatternRetryAndFlag(t *testing.T) {
	settings := nextStepTestSettings()
	attempts := nextStepTestAnswers("r7pre", "pre_check", 0, 2)
	attempts = append(attempts, nextStepTestAnswers("r7c1", "check", 1, 2)...)
	events := []Event{nextStepTestEvent("lesson-r7", EventLessonDelivered, "", 1)}

	t.Run("one failed check retries with check 2", func(t *testing.T) {
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 2 || !step.Retry {
			t.Errorf("NextStep() = %#v, want retry check 2", step)
		}
	})

	t.Run("two failed checks flag no clear pattern", func(t *testing.T) {
		withCheck2 := append(append([]Attempt(nil), attempts...), nextStepTestAnswers("r7c2", "check", 2, 2)...)
		step, err := NextStep(settings, withCheck2, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindNoClearPattern {
			t.Errorf("NextStep() = %#v, want no_clear_pattern flag", step)
		}
	})
}

func TestNextStepRule7LatePatternGetsTargetedHelp(t *testing.T) {
	settings := nextStepTestSettings()
	attempts := nextStepTestAnswers("latepre", "pre_check", 0, 2)
	attempts = append(attempts, nextStepTestAnswers("latec1", "check", 1, 2)...)
	attempts = append(attempts, []Attempt{
		nextStepTestAttempt("late2a", "lateq1", "check", 2, false, "late_tag"),
		nextStepTestAttempt("late2b", "lateq2", "check", 2, false, "late_tag"),
		nextStepTestAttempt("late2c", "lateq3", "check", 2, false, "late_tag"),
		nextStepTestAttempt("late2d", "lateq4", "check", 2, true, ""),
		nextStepTestAttempt("late2e", "lateq5", "check", 2, true, ""),
	}...)
	events := []Event{nextStepTestEvent("lesson-late", EventLessonDelivered, "", 1)}

	t.Run("new pattern after failed check 2 gets help, not a flag", func(t *testing.T) {
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionTargetedHelp || step.Tag != "late_tag" || step.CheckNo != 3 {
			t.Errorf("NextStep() = %#v, want targeted help for late_tag before check 3", step)
		}
	})

	helpEvents := append(append([]Event(nil), events...), nextStepTestEvent("help-late", EventTargetedHelpDelivered, "late_tag", 3))
	withIncompleteCheck3 := append(append([]Attempt(nil), attempts...), nextStepTestAnswers("latec3partial", "check", 3, 0)[:3]...)
	t.Run("incomplete check 3 after help is still requested", func(t *testing.T) {
		step, err := NextStep(settings, withIncompleteCheck3, helpEvents)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 3 {
			t.Errorf("NextStep() = %#v, want check 3", step)
		}
	})

	withFailedCheck3 := append(append([]Attempt(nil), attempts...), nextStepTestAnswers("latec3", "check", 3, 2)...)
	t.Run("failed check 3 after help flags pattern", func(t *testing.T) {
		step, err := NextStep(settings, withFailedCheck3, helpEvents)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindPattern {
			t.Errorf("NextStep() = %#v, want pattern flag", step)
		}
	})
}

func TestNextStepRule7C11PreCheckDoesNotCountAsFailedCheck(t *testing.T) {
	attempts := nextStepTestAnswers("c11pre", "pre_check", 0, 0)
	attempts = append(attempts, nextStepTestAnswers("c11c1", "check", 1, 2)...)
	events := []Event{nextStepTestEvent("lesson-c11", EventLessonDelivered, "", 1)}
	step, err := NextStep(nextStepTestSettings(), attempts, events)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionCheck || step.CheckNo != 2 || !step.Retry {
		t.Errorf("NextStep() = %#v, want retry check 2 without a flag", step)
	}
}

func TestNextStepRule7C12PreCheckNeverCausesFlag(t *testing.T) {
	attempts := nextStepTestAnswers("c12", "pre_check", 0, 0)
	step, err := NextStep(nextStepTestSettings(), attempts, nil)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action == ActionFlagTeacher {
		t.Errorf("Action = %q, pre-check must not cause a flag", step.Action)
	}
}

func TestNextStepRule6TopRankedTargetAndFlagEvidence(t *testing.T) {
	settings := nextStepTestSettings()
	attempts := nextStepTestAnswers("rankpre", "pre_check", 0, 2)
	attempts = append(attempts,
		nextStepTestAttempt("rank-a1", "rqa1", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("rank-a2", "rqa2", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("rank-a3", "rqa3", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("rank-a4", "rqa4", "pre_check", 0, false, "tag_a"),
		nextStepTestAttempt("rank-b1", "rqb1", "pre_check", 0, false, "tag_b"),
		nextStepTestAttempt("rank-b2", "rqb2", "pre_check", 0, false, "tag_b"),
		nextStepTestAttempt("rank-b3", "rqb3", "pre_check", 0, false, "tag_b"),
	)
	attempts = append(attempts, nextStepTestAnswers("rankc1", "check", 1, 2)...)
	events := []Event{nextStepTestEvent("lesson-rank", EventLessonDelivered, "", 1)}

	t.Run("top-ranked pattern is selected for help", func(t *testing.T) {
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionTargetedHelp || step.Tag != "tag_a" {
			t.Errorf("NextStep() = %#v, want targeted help for tag_a", step)
		}
	})

	helped := append(append([]Event(nil), events...),
		nextStepTestEvent("help-b", EventTargetedHelpDelivered, "tag_b", 2),
		nextStepTestEvent("help-a", EventTargetedHelpDelivered, "tag_a", 2),
	)
	failedCheck2 := append(append([]Attempt(nil), attempts...), nextStepTestAnswers("rankc2", "check", 2, 2)...)
	step, err := NextStep(settings, failedCheck2, helped)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindPattern {
		t.Fatalf("NextStep() = %#v, want pattern flag", step)
	}
	if len(step.Patterns) != 2 || len(step.CheckResults) != 3 {
		t.Errorf("flag evidence has %d patterns and %d check results, want 2 and 3", len(step.Patterns), len(step.CheckResults))
	}
	if !reflect.DeepEqual(step.TargetedHelpTags, []string{"tag_b", "tag_a"}) {
		t.Errorf("TargetedHelpTags = %#v, want [tag_b tag_a]", step.TargetedHelpTags)
	}
}

func TestNextStepSettingsDriveThresholds(t *testing.T) {
	t.Run("max_failed_checks 3 delays no-pattern flag", func(t *testing.T) {
		settings := nextStepTestSettings()
		settings.MaxFailedChecks = 3
		attempts := nextStepTestAnswers("maxpre", "pre_check", 0, 1)
		attempts = append(attempts, nextStepTestAnswers("maxc1", "check", 1, 2)...)
		attempts = append(attempts, nextStepTestAnswers("maxc2", "check", 2, 2)...)
		events := []Event{nextStepTestEvent("lesson-max", EventLessonDelivered, "", 1)}
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 3 || !step.Retry {
			t.Errorf("NextStep() = %#v, want retry check 3", step)
		}
		attempts = append(attempts, nextStepTestAnswers("maxc3", "check", 3, 2)...)
		step, err = NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindNoClearPattern {
			t.Errorf("NextStep() = %#v, want no_clear_pattern flag", step)
		}
	})

	t.Run("checks_after_targeted_help 2 delays pattern flag", func(t *testing.T) {
		settings := nextStepTestSettings()
		settings.ChecksAfterTargetedHelp = 2
		attempts := []Attempt{
			nextStepTestAttempt("help-pattern1", "hpq1", "pre_check", 0, false, "help_tag"),
			nextStepTestAttempt("help-pattern2", "hpq2", "pre_check", 0, false, "help_tag"),
			nextStepTestAttempt("help-pattern3", "hpq3", "pre_check", 0, false, "help_tag"),
			nextStepTestAttempt("help-pre4", "hpq4", "pre_check", 0, true, ""),
			nextStepTestAttempt("help-pre5", "hpq5", "pre_check", 0, true, ""),
		}
		attempts = append(attempts, nextStepTestAnswers("helpc1", "check", 1, 2)...)
		events := []Event{
			nextStepTestEvent("lesson-help2", EventLessonDelivered, "", 1),
			nextStepTestEvent("targeted-help2", EventTargetedHelpDelivered, "help_tag", 2),
		}
		attempts = append(attempts, nextStepTestAnswers("helpc2", "check", 2, 2)...)
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 3 {
			t.Errorf("NextStep() = %#v, want check 3 before flag threshold", step)
		}
		attempts = append(attempts, nextStepTestAnswers("helpc3", "check", 3, 2)...)
		step, err = NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionFlagTeacher || step.FlagKind != FlagKindPattern {
			t.Errorf("NextStep() = %#v, want pattern flag after second post-help check", step)
		}
	})

	t.Run("questions_per_check 3 makes three answers complete", func(t *testing.T) {
		settings := nextStepTestSettings()
		settings.QuestionsPerCheck = 3
		attempts := nextStepTestAnswers("qpcpre", "pre_check", 0, 2)
		attempts = append(attempts, nextStepTestAnswers("qpcc1", "check", 1, 3)[:3]...)
		events := []Event{nextStepTestEvent("lesson-qpc", EventLessonDelivered, "", 1)}
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionMoveOn {
			t.Errorf("Action = %q, want %q for a complete 3-answer check", step.Action, ActionMoveOn)
		}
	})
}

func TestNextStepRule1QuestionsPerPreCheckSetting(t *testing.T) {
	settings := nextStepTestSettings()
	settings.QuestionsPerPreCheck = 3
	attempts := nextStepTestAnswers("qppre", "pre_check", 0, 3)[:2]
	step, err := NextStep(settings, attempts, nil)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionPreCheck || step.CheckNo != 0 {
		t.Errorf("NextStep() = %#v, want pre_check at check 0", step)
	}
}

func TestNextStepRule1ValidatesSettings(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Settings)
	}{
		{name: "questions_per_pre_check below one", mutate: func(settings *Settings) { settings.QuestionsPerPreCheck = 0 }},
		{name: "questions_per_check below one", mutate: func(settings *Settings) { settings.QuestionsPerCheck = 0 }},
		{name: "max_failed_checks below one", mutate: func(settings *Settings) { settings.MaxFailedChecks = 0 }},
		{name: "checks_after_targeted_help below one", mutate: func(settings *Settings) { settings.ChecksAfterTargetedHelp = 0 }},
		{name: "invalid pass ratio remains an error", mutate: func(settings *Settings) { settings.PassRatio = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := nextStepTestSettings()
			tt.mutate(&settings)
			step, err := NextStep(settings, nil, nil)
			if err == nil {
				t.Fatal("NextStep() error = nil, want validation error")
			}
			if !reflect.DeepEqual(step, Step{}) {
				t.Errorf("NextStep() step = %#v, want zero Step on error", step)
			}
		})
	}
}

func TestNextStepRule1ValidatesEvents(t *testing.T) {
	tests := []struct {
		name   string
		events []Event
	}{
		{name: "unknown event kind", events: []Event{nextStepTestEvent("unknown-kind", "unknown", "", 1)}},
		{name: "empty event ID", events: []Event{nextStepTestEvent("", EventLessonDelivered, "", 1)}},
		{name: "targeted help without tag", events: []Event{nextStepTestEvent("missing-tag", EventTargetedHelpDelivered, "", 1)}},
		{name: "before check number below one", events: []Event{nextStepTestEvent("before-zero", EventLessonDelivered, "", 0)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step, err := NextStep(nextStepTestSettings(), nil, tt.events)
			if err == nil {
				t.Fatal("NextStep() error = nil, want event validation error")
			}
			if !reflect.DeepEqual(step, Step{}) {
				t.Errorf("NextStep() step = %#v, want zero Step on error", step)
			}
		})
	}
}

func TestNextStepRule1DuplicateEventIDsCountOnce(t *testing.T) {
	attempts := nextStepTestAnswers("dup-event-pre", "pre_check", 0, 3)
	attempts = append(attempts, nextStepTestAnswers("dup-event-c1", "check", 1, 2)...)
	events := []Event{
		nextStepTestEvent("dup-lesson", EventLessonDelivered, "", 1),
		nextStepTestEvent("dup-lesson", EventLessonDelivered, "", 1),
	}
	step, err := NextStep(nextStepTestSettings(), attempts, events)
	if err != nil {
		t.Fatalf("NextStep() error = %v", err)
	}
	if step.Action != ActionCheck || step.CheckNo != 2 || !step.Retry {
		t.Errorf("NextStep() = %#v, want retry check 2 with duplicate lesson event counted once", step)
	}
}

func TestNextStepRule1UsesEvaluateChecksAttemptValidation(t *testing.T) {
	tests := []struct {
		name     string
		attempts []Attempt
	}{
		{name: "unknown stage", attempts: []Attempt{nextStepTestAttempt("bad-stage", "q1", "unknown", 1, true, "")}},
		{name: "empty attempt ID", attempts: []Attempt{nextStepTestAttempt("", "q1", "check", 1, true, "")}},
		{name: "missing question ID", attempts: []Attempt{nextStepTestAttempt("missing-q", "", "check", 1, true, "")}},
		{name: "pre-check with nonzero check number", attempts: []Attempt{nextStepTestAttempt("pre-no", "q1", "pre_check", 1, true, "")}},
		{name: "check with zero check number", attempts: []Attempt{nextStepTestAttempt("check-zero", "q1", "check", 0, true, "")}},
		{name: "check with negative check number", attempts: []Attempt{nextStepTestAttempt("check-negative", "q1", "check", -1, true, "")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step, err := NextStep(nextStepTestSettings(), tt.attempts, nil)
			if err == nil {
				t.Fatal("NextStep() error = nil, want attempt validation error")
			}
			if !reflect.DeepEqual(step, Step{}) {
				t.Errorf("NextStep() step = %#v, want zero Step on error", step)
			}
		})
	}
}

func TestNextStepRule4IncompleteChecksTakePriorityOverPattern(t *testing.T) {
	settings := nextStepTestSettings()

	t.Run("incomplete check 1 with a pattern remains check 1", func(t *testing.T) {
		attempts := nextStepTestAnswers("r4patternpre", "pre_check", 0, 2)
		attempts = append(attempts,
			nextStepTestAttempt("r4pattern1", "r4patternq1", "check", 1, false, "same_tag"),
			nextStepTestAttempt("r4pattern2", "r4patternq2", "check", 1, false, "same_tag"),
			nextStepTestAttempt("r4pattern3", "r4patternq3", "check", 1, false, "same_tag"),
		)
		events := []Event{nextStepTestEvent("lesson-r4-pattern", EventLessonDelivered, "", 1)}
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 1 {
			t.Errorf("NextStep() = %#v, want check 1 for incomplete check", step)
		}
		if step.Action == ActionTargetedHelp || step.Action == ActionFlagTeacher {
			t.Errorf("incomplete check must not trigger targeted help or a flag: %#v", step)
		}
	})

	t.Run("incomplete check 2 after targeted help remains check 2", func(t *testing.T) {
		attempts := nextStepTestAnswers("r4help-pre", "pre_check", 0, 2)
		attempts = append(attempts,
			nextStepTestAttempt("r4help1", "r4helpq1", "check", 1, false, "help_tag"),
			nextStepTestAttempt("r4help2", "r4helpq2", "check", 1, false, "help_tag"),
			nextStepTestAttempt("r4help3", "r4helpq3", "check", 1, false, "help_tag"),
			nextStepTestAttempt("r4help4", "r4helpq4", "check", 1, false, ""),
			nextStepTestAttempt("r4help5", "r4helpq5", "check", 1, true, ""),
			nextStepTestAttempt("r4help-c2a", "r4help-c2q1", "check", 2, false, ""),
			nextStepTestAttempt("r4help-c2b", "r4help-c2q2", "check", 2, false, ""),
		)
		events := []Event{
			nextStepTestEvent("lesson-r4-help", EventLessonDelivered, "", 1),
			nextStepTestEvent("help-r4", EventTargetedHelpDelivered, "help_tag", 2),
		}
		step, err := NextStep(settings, attempts, events)
		if err != nil {
			t.Fatalf("NextStep() error = %v", err)
		}
		if step.Action != ActionCheck || step.CheckNo != 2 {
			t.Errorf("NextStep() = %#v, want check 2 for incomplete check", step)
		}
		if step.Action == ActionFlagTeacher {
			t.Errorf("incomplete check must not trigger a flag: %#v", step)
		}
	})
}

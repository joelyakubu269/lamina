package learning

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func checkAttempt(id, questionID, stage string, checkNo int, correct bool) Attempt {
	return Attempt{
		AttemptID:  id,
		QuestionID: questionID,
		Stage:      stage,
		CheckNo:    checkNo,
		Correct:    correct,
	}
}

func fiveAnswers(prefix, stage string, checkNo int, correct int) []Attempt {
	attempts := make([]Attempt, 0, 5)
	for i := 0; i < 5; i++ {
		attempts = append(attempts, checkAttempt(
			prefix+string(rune('a'+i)), prefix+"q"+string(rune('1'+i)), stage, checkNo, i < correct,
		))
	}
	return attempts
}

func TestEvaluateChecksAccuracyCases(t *testing.T) {
	settings := Settings{PassRatio: 0.8}
	tests := []struct {
		name      string
		caseID    string
		attempts  []Attempt
		want      []CheckResult
		wantEmpty bool
	}{
		{
			name:     "four of five has accuracy 0.8",
			caseID:   "B1",
			attempts: fiveAnswers("b1", "check", 1, 4),
			want:     []CheckResult{{CheckNo: 1, Stage: "check", Total: 5, Correct: 4, Accuracy: 0.8, Passed: true}},
		},
		{
			name:     "three of five has accuracy 0.6",
			caseID:   "B2",
			attempts: fiveAnswers("b2", "check", 1, 3),
			want:     []CheckResult{{CheckNo: 1, Stage: "check", Total: 5, Correct: 3, Accuracy: 0.6, Passed: false}},
		},
		{
			name:     "pre-check and checks are separate and ordered",
			caseID:   "B3",
			attempts: append(fiveAnswers("b3c2", "check", 2, 5), append(fiveAnswers("b3p", "pre_check", 0, 2), fiveAnswers("b3c1", "check", 1, 4)...)...),
			want: []CheckResult{
				{CheckNo: 0, Stage: "pre_check", Total: 5, Correct: 2, Accuracy: 0.4, Passed: false},
				{CheckNo: 1, Stage: "check", Total: 5, Correct: 4, Accuracy: 0.8, Passed: true},
				{CheckNo: 2, Stage: "check", Total: 5, Correct: 5, Accuracy: 1, Passed: true},
			},
		},
		{
			name:      "no attempts returns empty non-nil results",
			caseID:    "B4",
			attempts:  []Attempt{},
			wantEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.caseID+"/"+tt.name, func(t *testing.T) {
			got, err := EvaluateChecks(settings, tt.attempts)
			if err != nil {
				t.Fatalf("EvaluateChecks() error = %v", err)
			}
			if tt.wantEmpty {
				if got == nil || len(got) != 0 {
					t.Fatalf("EvaluateChecks() = %#v, want empty non-nil slice", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("EvaluateChecks() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestEvaluateChecksPassCases(t *testing.T) {
	tests := []struct {
		name     string
		caseID   string
		ratio    float64
		attempts []Attempt
		want     bool
	}{
		{name: "four of five passes", caseID: "C3", ratio: 0.8, attempts: fiveAnswers("c3", "check", 1, 4), want: true},
		{name: "three of five does not pass", caseID: "C4", ratio: 0.8, attempts: fiveAnswers("c4", "check", 1, 3), want: false},
		{name: "pre-check with a high score is still never marked passed", caseID: "C12", ratio: 0.2, attempts: fiveAnswers("c12", "pre_check", 0, 4), want: false},
		{name: "exact 4 of 5 boundary passes at 0.8", caseID: "boundary-4-of-5", ratio: 0.8, attempts: fiveAnswers("bd5", "check", 1, 4), want: true},
		{name: "exact 7 of 10 boundary passes at 0.7", caseID: "boundary-7-of-10", ratio: 0.7, attempts: append(fiveAnswers("bd10a", "check", 1, 5), fiveAnswers("bd10b", "check", 1, 2)...), want: true},
		{name: "3 of 5 is below 0.8", caseID: "boundary-3-of-5", ratio: 0.8, attempts: fiveAnswers("bd35", "check", 1, 3), want: false},
		{name: "a different pass ratio changes the result", caseID: "pass-ratio-setting", ratio: 0.6, attempts: fiveAnswers("ratio", "check", 1, 3), want: true},
		{name: "ratio 1 accepts five of five", caseID: "pass-ratio-one-all-correct", ratio: 1, attempts: fiveAnswers("ratio1a", "check", 1, 5), want: true},
		{name: "ratio 1 rejects four of five", caseID: "pass-ratio-one-not-all-correct", ratio: 1, attempts: fiveAnswers("ratio1b", "check", 1, 4), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.caseID+"/"+tt.name, func(t *testing.T) {
			got, err := EvaluateChecks(Settings{PassRatio: tt.ratio}, tt.attempts)
			if err != nil {
				t.Fatalf("EvaluateChecks() error = %v", err)
			}
			if len(got) != 1 {
				t.Fatalf("EvaluateChecks() returned %d results, want 1", len(got))
			}
			if got[0].Passed != tt.want {
				t.Errorf("Passed = %v, want %v", got[0].Passed, tt.want)
			}
		})
	}
}

func TestEvaluateChecksRejectsInvalidPassRatio(t *testing.T) {
	for _, tt := range []struct {
		name  string
		ratio float64
	}{
		{name: "zero", ratio: 0},
		{name: "negative", ratio: -0.1},
		{name: "above one", ratio: 1.01},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EvaluateChecks(Settings{PassRatio: tt.ratio}, fiveAnswers("invalid-ratio", "check", 1, 3))
			if err == nil {
				t.Fatal("EvaluateChecks() error = nil, want invalid pass_ratio error")
			}
			if got == nil || len(got) != 0 {
				t.Fatalf("EvaluateChecks() returned %#v on error, want empty non-nil slice", got)
			}
		})
	}
}

func TestEvaluateChecksDuplicatesCountOnce(t *testing.T) {
	attempts := fiveAnswers("duplicate", "check", 1, 3)
	attempts = append(attempts, attempts[0])
	got, err := EvaluateChecks(Settings{PassRatio: 0.8}, attempts)
	if err != nil {
		t.Fatalf("EvaluateChecks() error = %v", err)
	}
	want := []CheckResult{{CheckNo: 1, Stage: "check", Total: 5, Correct: 3, Accuracy: 0.6, Passed: false}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EvaluateChecks() = %#v, want %#v", got, want)
	}
}

func TestEvaluateChecksRejectsInvalidAttempts(t *testing.T) {
	tests := []struct {
		name     string
		attempts []Attempt
	}{
		{name: "unknown stage", attempts: []Attempt{checkAttempt("bad-stage", "q1", "unknown", 1, true)}},
		{name: "empty attempt ID", attempts: []Attempt{checkAttempt("", "q1", "check", 1, true)}},
		{name: "missing question ID", attempts: []Attempt{checkAttempt("missing-question", "", "check", 1, true)}},
		{name: "pre-check with nonzero check number", attempts: []Attempt{checkAttempt("pre-number", "q1", "pre_check", 1, true)}},
		{name: "check with zero check number", attempts: []Attempt{checkAttempt("check-zero", "q1", "check", 0, true)}},
		{name: "check with negative check number", attempts: []Attempt{checkAttempt("check-negative", "q1", "check", -1, true)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EvaluateChecks(Settings{PassRatio: 0.8}, tt.attempts)
			if err == nil {
				t.Fatal("EvaluateChecks() error = nil, want invalid attempt error")
			}
			if got == nil || len(got) != 0 {
				t.Fatalf("EvaluateChecks() returned %#v on error, want empty non-nil slice", got)
			}
		})
	}
}

func TestLoadSettingsPassRatioCompatibility(t *testing.T) {
	tests := []struct {
		name string
		json string
		want Settings
	}{
		{
			name: "accepts only the two pattern keys",
			json: `{"pattern_min_repeats":3,"pattern_min_distinct_questions":2}`,
			want: Settings{PatternMinRepeats: 3, PatternMinDistinctQuestions: 2},
		},
		{
			name: "accepts pass_ratio",
			json: `{"pattern_min_repeats":3,"pattern_min_distinct_questions":2,"pass_ratio":0.8}`,
			want: Settings{PatternMinRepeats: 3, PatternMinDistinctQuestions: 2, PassRatio: 0.8},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(tt.json), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := LoadSettings(path)
			if err != nil {
				t.Fatalf("LoadSettings() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("LoadSettings() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestEvaluateChecksInvalidAttemptReturnsNoPartialResults(t *testing.T) {
	tests := []struct {
		name    string
		caseID  string
		invalid Attempt
	}{
		{
			name:    "unknown stage after valid check attempts",
			caseID:  "partial-output-unknown-stage",
			invalid: checkAttempt("bad-stage", "bad-q", "unknown", 1, true),
		},
		{
			name:    "check number zero after valid check attempts",
			caseID:  "partial-output-check-zero",
			invalid: checkAttempt("bad-check-no", "bad-q", "check", 0, true),
		},
	}
	for _, tt := range tests {
		t.Run(tt.caseID+"/"+tt.name, func(t *testing.T) {
			attempts := append(fiveAnswers("partial", "check", 1, 4), tt.invalid)
			got, err := EvaluateChecks(Settings{PassRatio: 0.8}, attempts)
			if err == nil {
				t.Fatal("EvaluateChecks() error = nil, want invalid attempt error")
			}
			if got == nil || len(got) != 0 {
				t.Fatalf("EvaluateChecks() returned %#v on error, want empty non-nil slice", got)
			}
		})
	}
}

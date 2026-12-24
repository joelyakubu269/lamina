package learning

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDetectPatternsCasesA1ToA12(t *testing.T) {
	settings := Settings{
		PatternMinRepeats:           3,
		PatternMinDistinctQuestions: 2,
	}

	tests := []struct {
		name      string
		caseID    string
		attempts  []Attempt
		want      []Pattern
		wantError bool
	}{
		{
			name:   "tag repeated on three questions",
			caseID: "A1",
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{wantPattern("adds_tops_and_bottoms", 3, 3, "2026-12-05T09:02:00Z")},
		},
		{
			name:   "tag repeated on exactly two questions",
			caseID: "A2",
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
				attempt("a3", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{wantPattern("adds_tops_and_bottoms", 3, 2, "2026-12-05T09:02:00Z")},
		},
		{
			name:   "three repeats on one question do not qualify",
			caseID: "A3",
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
				attempt("a3", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{},
		},
		{
			name:   "two repeats do not qualify",
			caseID: "A4",
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
			),
			want: []Pattern{},
		},
		{
			name:   "different tags do not combine",
			caseID: "A5",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, false, "tag_one", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "tag_two", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "tag_three", "2026-12-05T09:02:00Z"),
			},
			want: []Pattern{},
		},
		{
			name:   "correct tagged answers are ignored",
			caseID: "A6",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, true, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, true, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, true, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
			},
			want: []Pattern{},
		},
		{
			name:   "wrong untagged answers do not create a pattern",
			caseID: "A7",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, false, "", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "", "2026-12-05T09:02:00Z"),
			},
			want: []Pattern{},
		},
		{
			name:   "pre-check and check answers combine",
			caseID: "A8",
			attempts: taggedAttempts(
				attempt("a1", "q1", "pre_check", 0, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{wantPattern("adds_tops_and_bottoms", 3, 3, "2026-12-05T09:02:00Z")},
		},
		{
			name:   "all qualifying tags rank by count then recency",
			caseID: "A9",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, false, "tag_a", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "tag_a", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "tag_a", "2026-12-05T09:02:00Z"),
				attempt("b1", "q1", "check", 1, false, "tag_b", "2026-12-05T09:03:00Z"),
				attempt("b2", "q2", "check", 1, false, "tag_b", "2026-12-05T09:04:00Z"),
				attempt("b3", "q3", "check", 1, false, "tag_b", "2026-12-05T09:05:00Z"),
				attempt("c1", "q1", "check", 1, false, "tag_c", "2026-12-05T09:06:00Z"),
				attempt("c2", "q2", "check", 1, false, "tag_c", "2026-12-05T09:07:00Z"),
				attempt("c3", "q3", "check", 1, false, "tag_c", "2026-12-05T09:08:00Z"),
				attempt("c4", "q4", "check", 1, false, "tag_c", "2026-12-05T09:09:00Z"),
			},
			want: []Pattern{
				wantPattern("tag_c", 4, 4, "2026-12-05T09:09:00Z"),
				wantPattern("tag_b", 3, 3, "2026-12-05T09:05:00Z"),
				wantPattern("tag_a", 3, 3, "2026-12-05T09:02:00Z"),
			},
		},
		{
			name:   "higher count ranks before a more recent tag",
			caseID: "A9",
			attempts: []Attempt{
				attempt("older1", "q1", "check", 1, false, "older_tag", "2026-12-05T09:00:00Z"),
				attempt("older2", "q2", "check", 1, false, "older_tag", "2026-12-05T09:01:00Z"),
				attempt("older3", "q3", "check", 1, false, "older_tag", "2026-12-05T09:02:00Z"),
				attempt("older4", "q4", "check", 1, false, "older_tag", "2026-12-05T09:03:00Z"),
				attempt("newer1", "q1", "check", 1, false, "newer_tag", "2026-12-05T09:04:00Z"),
				attempt("newer2", "q2", "check", 1, false, "newer_tag", "2026-12-05T09:05:00Z"),
				attempt("newer3", "q3", "check", 1, false, "newer_tag", "2026-12-05T09:06:00Z"),
			},
			want: []Pattern{
				wantPattern("older_tag", 4, 4, "2026-12-05T09:03:00Z"),
				wantPattern("newer_tag", 3, 3, "2026-12-05T09:06:00Z"),
			},
		},
		{
			name:     "empty attempts return no patterns",
			caseID:   "A10",
			attempts: []Attempt{},
			want:     []Pattern{},
		},
		{
			name:   "duplicate attempt IDs count once",
			caseID: "A11",
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a1", "q1", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:02:00Z"),
				attempt("a3", "q3", "check", 1, false, "adds_tops_and_bottoms", "2026-12-05T09:03:00Z"),
			),
			want: []Pattern{wantPattern("adds_tops_and_bottoms", 3, 3, "2026-12-05T09:03:00Z")},
		},
		{
			name:   "unknown stage errors without partial patterns",
			caseID: "A12",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, false, "tag", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "tag", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "tag", "2026-12-05T09:02:00Z"),
				attempt("bad", "q4", "unknown", 1, false, "other", "2026-12-05T09:03:00Z"),
			},
			wantError: true,
		},
		{
			name:   "missing question ID errors without partial patterns",
			caseID: "A12",
			attempts: []Attempt{
				attempt("a1", "q1", "check", 1, false, "tag", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "tag", "2026-12-05T09:01:00Z"),
				attempt("a3", "", "check", 1, false, "tag", "2026-12-05T09:02:00Z"),
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.caseID+"/"+tt.name, func(t *testing.T) {
			got, err := DetectPatterns(settings, tt.attempts)
			if tt.wantError {
				if err == nil {
					t.Fatal("DetectPatterns() error = nil, want an error")
				}
				if len(got) != 0 {
					t.Fatalf("DetectPatterns() returned partial patterns on error: %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("DetectPatterns() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DetectPatterns() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestLoadSettingsFromJSONFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := Settings{
		PatternMinRepeats:           3,
		PatternMinDistinctQuestions: 2,
	}
	if err := os.WriteFile(path, []byte(`{"pattern_min_repeats": 3, "pattern_min_distinct_questions": 2}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSettings(path)
	if err != nil {
		t.Fatalf("LoadSettings() error = %v", err)
	}
	if got != want {
		t.Errorf("LoadSettings() = %#v, want %#v", got, want)
	}
}

func TestLoadSettingsErrors(t *testing.T) {
	t.Run("file does not exist", func(t *testing.T) {
		_, err := LoadSettings(filepath.Join(t.TempDir(), "missing.json"))
		if err == nil {
			t.Fatal("LoadSettings() error = nil, want an error")
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "invalid.json")
		if err := os.WriteFile(path, []byte(`{"pattern_min_repeats":`), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSettings(path); err == nil {
			t.Fatal("LoadSettings() error = nil, want an error")
		}
	})

	invalidSettings := []struct {
		name string
		json string
	}{
		{name: "missing pattern_min_repeats", json: `{"pattern_min_distinct_questions": 2}`},
		{name: "missing pattern_min_distinct_questions", json: `{"pattern_min_repeats": 3}`},
		{name: "pattern_min_repeats less than 1", json: `{"pattern_min_repeats": 0, "pattern_min_distinct_questions": 2}`},
		{name: "pattern_min_distinct_questions less than 1", json: `{"pattern_min_repeats": 3, "pattern_min_distinct_questions": 0}`},
	}
	for _, tt := range invalidSettings {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(tt.json), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadSettings(path); err == nil {
				t.Fatal("LoadSettings() error = nil, want an error")
			}
		})
	}
}

func TestDetectPatternsRejectsInvalidSettings(t *testing.T) {
	attempts := taggedAttempts(
		attempt("a1", "q1", "check", 1, false, "tag", "2026-12-05T09:00:00Z"),
		attempt("a2", "q2", "check", 1, false, "tag", "2026-12-05T09:01:00Z"),
		attempt("a3", "q3", "check", 1, false, "tag", "2026-12-05T09:02:00Z"),
	)

	tests := []struct {
		name     string
		settings Settings
	}{
		{
			name: "pattern_min_repeats less than 1",
			settings: Settings{
				PatternMinRepeats:           0,
				PatternMinDistinctQuestions: 2,
			},
		},
		{
			name: "pattern_min_distinct_questions less than 1",
			settings: Settings{
				PatternMinRepeats:           3,
				PatternMinDistinctQuestions: 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DetectPatterns(tt.settings, attempts)
			if err == nil {
				t.Fatal("DetectPatterns() error = nil, want an error")
			}
			if len(got) != 0 {
				t.Fatalf("DetectPatterns() returned partial patterns on error: %#v", got)
			}
		})
	}
}

func TestChangingPatternSettingsChangesResult(t *testing.T) {
	attempts := taggedAttempts(
		attempt("a1", "q1", "check", 1, false, "same_tag", "2026-12-05T09:00:00Z"),
		attempt("a2", "q2", "check", 1, false, "same_tag", "2026-12-05T09:01:00Z"),
	)

	tests := []struct {
		name     string
		settings Settings
		want     []Pattern
	}{
		{
			name: "lower repeat threshold makes a pattern appear",
			settings: Settings{
				PatternMinRepeats:           2,
				PatternMinDistinctQuestions: 2,
			},
			want: []Pattern{wantPattern("same_tag", 2, 2, "2026-12-05T09:01:00Z")},
		},
		{
			name: "higher repeat threshold removes the pattern",
			settings: Settings{
				PatternMinRepeats:           4,
				PatternMinDistinctQuestions: 2,
			},
			want: []Pattern{},
		},
		{
			name: "higher distinct question threshold removes the pattern",
			settings: Settings{
				PatternMinRepeats:           3,
				PatternMinDistinctQuestions: 4,
			},
			want: []Pattern{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DetectPatterns(tt.settings, attempts)
			if err != nil {
				t.Fatalf("DetectPatterns() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DetectPatterns() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDistinctQuestionThresholdIsReadFromSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings Settings
		attempts []Attempt
		want     []Pattern
	}{
		{
			name: "threshold of four excludes three distinct questions",
			settings: Settings{
				PatternMinRepeats:           3,
				PatternMinDistinctQuestions: 4,
			},
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "same_tag", "2026-12-05T09:00:00Z"),
				attempt("a2", "q2", "check", 1, false, "same_tag", "2026-12-05T09:01:00Z"),
				attempt("a3", "q3", "check", 1, false, "same_tag", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{},
		},
		{
			name: "threshold of one includes three repeats on one question",
			settings: Settings{
				PatternMinRepeats:           3,
				PatternMinDistinctQuestions: 1,
			},
			attempts: taggedAttempts(
				attempt("a1", "q1", "check", 1, false, "same_tag", "2026-12-05T09:00:00Z"),
				attempt("a2", "q1", "check", 1, false, "same_tag", "2026-12-05T09:01:00Z"),
				attempt("a3", "q1", "check", 1, false, "same_tag", "2026-12-05T09:02:00Z"),
			),
			want: []Pattern{wantPattern("same_tag", 3, 1, "2026-12-05T09:02:00Z")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DetectPatterns(tt.settings, tt.attempts)
			if err != nil {
				t.Fatalf("DetectPatterns() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DetectPatterns() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDetectPatternsRejectsEmptyAttemptID(t *testing.T) {
	settings := Settings{
		PatternMinRepeats:           2,
		PatternMinDistinctQuestions: 2,
	}
	attempts := taggedAttempts(
		attempt("", "q1", "check", 1, false, "same_tag", "2026-12-05T09:00:00Z"),
		attempt("", "q2", "check", 1, false, "same_tag", "2026-12-05T09:01:00Z"),
	)

	got, err := DetectPatterns(settings, attempts)
	if err == nil {
		t.Fatal("DetectPatterns() error = nil, want an error for empty AttemptID")
	}
	if len(got) != 0 {
		t.Fatalf("DetectPatterns() returned partial patterns on error: %#v", got)
	}
}

func TestEqualCountAndLastSeenPatternsSortByTagName(t *testing.T) {
	settings := Settings{
		PatternMinRepeats:           3,
		PatternMinDistinctQuestions: 2,
	}
	firstOrder := taggedAttempts(
		attempt("z1", "q1", "check", 1, false, "zeta", "2026-12-05T09:00:00Z"),
		attempt("a1", "q1", "check", 1, false, "alpha", "2026-12-05T09:00:00Z"),
		attempt("z2", "q2", "check", 1, false, "zeta", "2026-12-05T09:01:00Z"),
		attempt("a2", "q2", "check", 1, false, "alpha", "2026-12-05T09:01:00Z"),
		attempt("z3", "q3", "check", 1, false, "zeta", "2026-12-05T09:02:00Z"),
		attempt("a3", "q3", "check", 1, false, "alpha", "2026-12-05T09:02:00Z"),
	)
	secondOrder := taggedAttempts(
		attempt("a3", "q3", "check", 1, false, "alpha", "2026-12-05T09:02:00Z"),
		attempt("z3", "q3", "check", 1, false, "zeta", "2026-12-05T09:02:00Z"),
		attempt("a2", "q2", "check", 1, false, "alpha", "2026-12-05T09:01:00Z"),
		attempt("z2", "q2", "check", 1, false, "zeta", "2026-12-05T09:01:00Z"),
		attempt("a1", "q1", "check", 1, false, "alpha", "2026-12-05T09:00:00Z"),
		attempt("z1", "q1", "check", 1, false, "zeta", "2026-12-05T09:00:00Z"),
	)
	want := []Pattern{
		wantPattern("alpha", 3, 3, "2026-12-05T09:02:00Z"),
		wantPattern("zeta", 3, 3, "2026-12-05T09:02:00Z"),
	}

	for name, attempts := range map[string][]Attempt{
		"first attempt order":  firstOrder,
		"second attempt order": secondOrder,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := DetectPatterns(settings, attempts)
			if err != nil {
				t.Fatalf("DetectPatterns() error = %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("DetectPatterns() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestLoadSettingsRejectsUnknownJSONKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := []byte(`{"pattern_min_repeats": 3, "pattern_min_distinct_questions": 2, "pattern_min_repeat": 3}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadSettings(path); err == nil {
		t.Fatal("LoadSettings() error = nil, want an error for an unknown JSON key")
	}
}

func taggedAttempts(attempts ...Attempt) []Attempt {
	return attempts
}

func attempt(id, questionID, stage string, checkNo int, correct bool, tag, at string) Attempt {
	var tagValue *string
	if tag != "" {
		tagValue = &tag
	}
	return Attempt{
		AttemptID:  id,
		QuestionID: questionID,
		Stage:      stage,
		CheckNo:    checkNo,
		Correct:    correct,
		Tag:        tagValue,
		AnswerMS:   4200,
		At:         mustParseTime(at),
	}
}

func wantPattern(tag string, count, distinctQuestions int, lastSeen string) Pattern {
	return Pattern{
		Tag:               tag,
		Count:             count,
		DistinctQuestions: distinctQuestions,
		LastSeen:          mustParseTime(lastSeen),
	}
}

func mustParseTime(value string) time.Time {
	tm, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return tm
}

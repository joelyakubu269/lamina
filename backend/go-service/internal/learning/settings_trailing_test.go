package learning

import (
	"os"
	"path/filepath"
	"testing"
)

const trailingTestSettingsJSON = `{"pattern_min_repeats": 3, "pattern_min_distinct_questions": 2}`

func writeTrailingTestFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadSettingsRejectsTrailingJSON(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{name: "text after the object", json: trailingTestSettingsJSON + ` garbage`},
		{name: "two objects in a row", json: trailingTestSettingsJSON + ` ` + trailingTestSettingsJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := LoadSettings(writeTrailingTestFile(t, tt.json)); err == nil {
				t.Fatal("LoadSettings() error = nil, want an error for content after the settings object")
			}
		})
	}
}

func TestLoadSettingsAcceptsTrailingWhitespace(t *testing.T) {
	want := Settings{PatternMinRepeats: 3, PatternMinDistinctQuestions: 2}
	got, err := LoadSettings(writeTrailingTestFile(t, trailingTestSettingsJSON+"\n\n"))
	if err != nil {
		t.Fatalf("LoadSettings() error = %v, want none for a file ending in newlines", err)
	}
	if got != want {
		t.Errorf("LoadSettings() = %#v, want %#v", got, want)
	}
}

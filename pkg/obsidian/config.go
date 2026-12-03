package obsidian

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ObsidianAppConfig represents relevant fields from .obsidian/app.json.
type ObsidianAppConfig struct {
	NewFileLocation   string   `json:"newFileLocation"`
	NewFileFolderPath string   `json:"newFileFolderPath"`
	UserIgnoreFilters []string `json:"userIgnoreFilters"`
}

// DailyNotesConfig represents relevant fields from .obsidian/daily-notes.json.
type DailyNotesConfig struct {
	Folder   string `json:"folder"`
	Format   string `json:"format"`
	Template string `json:"template"`
}

// ExcludedPaths reads the userIgnoreFilters from .obsidian/app.json and returns
// the list of path patterns to exclude. Returns nil if the config is absent or unreadable.
func ExcludedPaths(vaultPath string) []string {
	data, err := os.ReadFile(filepath.Join(vaultPath, ".obsidian", "app.json"))
	if err != nil {
		return nil
	}

	var config ObsidianAppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil
	}

	return config.UserIgnoreFilters
}

// DefaultNoteFolder reads the configured default folder for new notes from
// .obsidian/app.json. Returns "" if not configured or unreadable (caller
// should use vault root).
func DefaultNoteFolder(vaultPath string) string {
	data, err := os.ReadFile(filepath.Join(vaultPath, ".obsidian", "app.json"))
	if err != nil {
		return ""
	}

	var config ObsidianAppConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return ""
	}

	if config.NewFileLocation == "folder" && config.NewFileFolderPath != "" {
		return config.NewFileFolderPath
	}

	return ""
}

// ReadDailyNotesConfig reads the daily notes plugin config from the vault.
// Returns zero-value config if unreadable.
func ReadDailyNotesConfig(vaultPath string) DailyNotesConfig {
	data, err := os.ReadFile(filepath.Join(vaultPath, ".obsidian", "daily-notes.json"))
	if err != nil {
		return DailyNotesConfig{}
	}

	var config DailyNotesConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return DailyNotesConfig{}
	}

	return config
}

// ApplyDefaultFolder prepends the configured default note folder to noteName
// when noteName has no explicit path (no "/"). If the note name already
// contains a "/", it is treated as an explicit path and returned unchanged.
// Falls back to the original name if no default folder is configured.
func ApplyDefaultFolder(noteName, vaultPath string) string {
	if strings.Contains(noteName, "/") {
		return noteName
	}
	if folder := DefaultNoteFolder(vaultPath); folder != "" {
		return folder + "/" + noteName
	}
	return noteName
}

// momentTokens maps Moment.js tokens to Go layouts. Order matters: longer
// tokens must come before shorter ones.
var momentTokens = []struct {
	moment string
	goFmt  string
}{
	{"YYYY", "2006"},
	{"YY", "06"},
	{"MMMM", "January"},
	{"MMM", "Jan"},
	{"MM", "01"},
	{"M", "1"},
	{"DD", "02"},
	{"D", "2"},
	{"dddd", "Monday"},
	{"ddd", "Mon"},
	{"HH", "15"},
	{"hh", "03"},
	{"h", "3"},
	{"mm", "04"},
	{"ss", "05"},
	{"A", "PM"},
	{"a", "pm"},
}

// MomentToGoFormat converts a Moment.js date format string to a Go time layout.
// It uses a two-pass approach with placeholders to avoid cascading replacements
// (e.g., replacing "a" inside "January").
//
// Note: the Moment.js "dd" token (2-letter weekday like "Mo", "Tu") has no Go
// equivalent and is not supported. Neither are "Do" and "[literal]" text, which
// FormatMomentDate handles.
func MomentToGoFormat(momentFmt string) string {
	// Pass 1: replace Moment tokens with unique placeholders.
	result := momentFmt
	for i, r := range momentTokens {
		placeholder := fmt.Sprintf("\x00%d\x00", i)
		result = strings.ReplaceAll(result, r.moment, placeholder)
	}

	// Pass 2: replace placeholders with Go format strings.
	for i, r := range momentTokens {
		placeholder := fmt.Sprintf("\x00%d\x00", i)
		result = strings.ReplaceAll(result, placeholder, r.goFmt)
	}

	return result
}

// FormatMomentDate formats t with a Moment.js format string, the way Obsidian
// names daily notes. Besides the tokens MomentToGoFormat knows, it supports
// "Do" (day of month with an English ordinal, "3rd") and "[text]" escapes,
// whose text is copied as is.
func FormatMomentDate(t time.Time, momentFmt string) string {
	var b strings.Builder
	for rest := momentFmt; rest != ""; {
		if rest[0] == '[' {
			if end := strings.IndexByte(rest, ']'); end > 0 {
				b.WriteString(rest[1:end])
				rest = rest[end+1:]
				continue
			}
		}
		if strings.HasPrefix(rest, "Do") {
			b.WriteString(ordinal(t.Day()))
			rest = rest[2:]
			continue
		}
		matched := false
		for _, r := range momentTokens {
			if strings.HasPrefix(rest, r.moment) {
				b.WriteString(t.Format(r.goFmt))
				rest = rest[len(r.moment):]
				matched = true
				break
			}
		}
		if !matched {
			b.WriteByte(rest[0])
			rest = rest[1:]
		}
	}
	return b.String()
}

func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

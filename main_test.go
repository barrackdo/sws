package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func newTestModel(width, height int, language string, count int) model {
	in := textinput.New()
	in.SetValue("vscode")
	in.Blur()
	in.Width = max(8, min(70, width-4))

	apps := make([]app, count)
	for i := range apps {
		apps[i] = app{
			Name:        fmt.Sprintf("app-%02d", i+1),
			Version:     fmt.Sprintf("1.0.%d", i),
			Description: "Sample application description for testing layout and wrapping.",
			Homepage:    "https://example.com",
			License:     "MIT",
			Metadata: metadata{
				Repository: "https://github.com/ScoopInstaller/Main",
				Committed:  "2026-01-01T00:00:00Z",
			},
		}
	}

	return model{
		input:    in,
		query:    "vscode",
		language: language,
		apps:     apps,
		total:    count,
		width:    width,
		height:   height,
	}
}

func TestViewMatchesWindowHeight(t *testing.T) {
	cases := []struct {
		name     string
		width    int
		height   int
		language string
		count    int
		loading  bool
		err      error
		detail   bool
	}{
		{name: "full list 80x24 ja", width: 80, height: 24, language: "ja", count: 40},
		{name: "full list 100x40 en", width: 100, height: 40, language: "en", count: 60},
		{name: "few items 80x30 ja", width: 80, height: 30, language: "ja", count: 3},
		{name: "empty results 80x25 ja", width: 80, height: 25, language: "ja", count: 0},
		{name: "loading with list 80x24 ja", width: 80, height: 24, language: "ja", count: 20, loading: true},
		{name: "error state 80x24 en", width: 80, height: 24, language: "en", count: 0, err: errors.New("connection failed")},
		{name: "narrow window 50x20 ja", width: 50, height: 20, language: "ja", count: 25},
		{name: "short window 80x12 en", width: 80, height: 12, language: "en", count: 20},
		{name: "detail view 80x24 ja", width: 80, height: 24, language: "ja", count: 10, detail: true},
		{name: "detail view narrow 40x15 ja", width: 40, height: 15, language: "ja", count: 10, detail: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(tc.width, tc.height, tc.language, tc.count)
			m.loading = tc.loading
			m.err = tc.err
			if tc.detail {
				m.openDetail()
			}

			view := m.View()
			lines := strings.Split(view, "\n")
			if len(lines) != tc.height {
				t.Fatalf("expected %d lines, got %d\nview:\n%s", tc.height, len(lines), view)
			}
			for i, line := range lines {
				if w := lipgloss.Width(line); w > tc.width {
					t.Errorf("line %d width %d exceeds window width %d: %q", i+1, w, tc.width, line)
				}
			}
		})
	}
}

func TestViewUsesAvailableHeightForItems(t *testing.T) {
	m := newTestModel(100, 30, "ja", 50)
	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) != 30 {
		t.Fatalf("expected 30 lines, got %d", len(lines))
	}

	itemCount := 0
	for _, line := range lines {
		if strings.Contains(line, "app-") {
			itemCount++
		}
	}
	// Fixed lines for 100x30 ja: 3 top + 4 list header + 1 list footer + 1 gap + 1 help = 10 -> 20 items
	if itemCount != 20 {
		t.Fatalf("expected 20 visible items for height 30, got %d", itemCount)
	}
}

func TestTruncateAndPadRightDisplayWidth(t *testing.T) {
	s := padRight("アプリ名テスト", 10)
	if w := lipgloss.Width(s); w != 10 {
		t.Fatalf("expected display width 10, got %d (%q)", w, s)
	}
	short := padRight("abc", 8)
	if w := lipgloss.Width(short); w != 8 {
		t.Fatalf("expected display width 8, got %d (%q)", w, short)
	}
}

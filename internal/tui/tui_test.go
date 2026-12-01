package tui

import (
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestViewRendersSearchAndHelp(t *testing.T) {
	m := newModel("metric")
	view := m.View()
	for _, want := range []string{"GoWeather", "Search", "enter search"} {
		if !strings.Contains(view, want) {
			t.Errorf("View() missing %q", want)
		}
	}
}

func TestProgramStartsAndQuits(t *testing.T) {
	p := tea.NewProgram(newModel("metric"),
		tea.WithInput(strings.NewReader("\x03")), // ctrl+c
		tea.WithOutput(io.Discard),
	)
	if _, err := p.Run(); err != nil {
		t.Fatalf("TUI program failed: %v", err)
	}
}

func TestUnitToggleOnlyWhenInputEmpty(t *testing.T) {
	m := newModel("metric")
	m.input.SetValue("London")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if m.units != "metric" {
		t.Fatalf("units changed while typing: %q", m.units)
	}

	m.input.SetValue("")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if m.units != "imperial" {
		t.Fatalf("units = %q, want imperial", m.units)
	}
}

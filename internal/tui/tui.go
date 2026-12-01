// Package tui provides an interactive terminal interface powered by Bubble Tea.
package tui

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/SMHO179/GoWeather/internal/geocoding"
	"github.com/SMHO179/GoWeather/internal/weather"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	sectionStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("111"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	valueStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	hotStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	boxStyle     = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)
)

// fetchedMsg carries an async geocoding + weather result to the model.
type fetchedMsg struct {
	loc  *geocoding.Result
	data *weather.Response
	err  error
}

type model struct {
	input   textinput.Model
	spin    spinner.Model
	loc     *geocoding.Result
	data    *weather.Response
	units   string
	loading bool
	err     error
}

// Run starts the interactive UI in an alternate screen buffer.
func Run(units string) error {
	_, err := tea.NewProgram(newModel(units), tea.WithAltScreen()).Run()
	return err
}

func newModel(units string) *model {
	input := textinput.New()
	input.Placeholder = "London"
	input.Prompt = "> "
	input.CharLimit = 64
	input.Width = 28
	input.Focus()
	input.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	input.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	spin := spinner.New()
	spin.Spinner = spinner.Dot
	spin.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := &model{input: input, spin: spin, units: units}
	if city := strings.TrimSpace(os.Getenv("GOWEATHER_CITY")); city != "" {
		m.input.SetValue(city)
	}
	return m
}

func (m *model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if city := strings.TrimSpace(m.input.Value()); city != "" {
		m.loading = true
		cmds = append(cmds, m.search(city))
	}
	return tea.Batch(cmds...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch key {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.input.Value() != "" {
				m.input.SetValue("")
				m.err = nil
				return m, nil
			}
			return m, tea.Quit
		case "enter":
			city := strings.TrimSpace(m.input.Value())
			if city == "" {
				m.err = fmt.Errorf("enter a city name first")
				return m, nil
			}
			m.err = nil
			m.loading = true
			return m, m.search(city)
		case "u", "r":
			if m.input.Value() != "" {
				// Let the text input receive the keystroke instead.
				break
			}
			if key == "u" {
				if m.units == "metric" {
					m.units = "imperial"
				} else {
					m.units = "metric"
				}
			}
			if m.loc != nil {
				m.loading = true
				return m, m.load(*m.loc)
			}
			return m, nil
		}

	case fetchedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.loc = msg.loc
		m.data = msg.data
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("GoWeather") + "  " + mutedStyle.Render("· Open-Meteo") + "\n\n")
	b.WriteString(boxStyle.Render("Search  "+m.input.View()) + "\n")

	if m.loading {
		b.WriteString("\n" + m.spin.View() + "  " + mutedStyle.Render("Fetching weather...") + "\n")
	}
	if m.err != nil {
		b.WriteString("\n" + errorStyle.Render("✗ "+m.err.Error()) + "\n")
	}
	if m.data != nil {
		b.WriteString("\n" + m.renderWeather())
	}
	b.WriteString("\n" + mutedStyle.Render("enter search · u units / r refresh (when input empty) · esc clear/quit · ctrl+c quit") + "\n")
	return b.String()
}

func (m *model) renderWeather() string {
	temp, wind, precip := unitsOf(m.units)
	icon, desc := weather.Condition(m.data.Current.WeatherCode)
	c := m.data.Current

	var b strings.Builder
	b.WriteString(sectionStyle.Render("Current") + "  " + mutedStyle.Render(m.loc.Label()) + "\n")
	row := func(label, value string) {
		b.WriteString("  " + mutedStyle.Render(pad(label, 13)) + valueStyle.Render(value) + "\n")
	}
	row("Temperature", fmt.Sprintf("%.1f%s  %s %s", c.Temperature2M, temp, icon, desc))
	row("Feels like", fmt.Sprintf("%.1f%s", c.ApparentTemperature, temp))
	row("Humidity", fmt.Sprintf("%d%%", c.RelativeHumidity2M))
	row("Wind", fmt.Sprintf("%.0f %s %s", c.WindSpeed10M, wind, weather.Compass(c.WindDirection10M)))
	row("Pressure", fmt.Sprintf("%.0f hPa", c.SurfacePressure))
	row("Precipitation", fmt.Sprintf("%.1f %s", c.Precipitation, precip))
	row("Updated", c.Time)

	b.WriteString("\n" + sectionStyle.Render("Forecast") + "\n")
	for i, date := range m.data.Daily.Time {
		if i >= 5 || i >= len(m.data.Daily.WeatherCode) ||
			i >= len(m.data.Daily.Temperature2MMax) || i >= len(m.data.Daily.Temperature2MMin) {
			break
		}
		icon, desc := weather.Condition(m.data.Daily.WeatherCode[i])
		high := fmt.Sprintf("%d%s", int(math.Round(m.data.Daily.Temperature2MMax[i])), temp)
		low := fmt.Sprintf("%d%s", int(math.Round(m.data.Daily.Temperature2MMin[i])), temp)
		b.WriteString("  " + mutedStyle.Render(formatDay(date)) + "  " + icon + "  " +
			valueStyle.Render(pad(desc, 15)) + hotStyle.Render(high) +
			mutedStyle.Render(" / ") + valueStyle.Render(low) + "\n")
	}
	return b.String()
}

func (m *model) search(city string) tea.Cmd {
	return func() tea.Msg {
		loc, err := geocoding.NewClient().Search(context.Background(), city)
		if err != nil {
			return fetchedMsg{err: err}
		}
		return m.load(*loc)()
	}
}

func (m *model) load(loc geocoding.Result) tea.Cmd {
	units := m.units
	return func() tea.Msg {
		data, err := weather.NewClient().Get(context.Background(), loc.Latitude, loc.Longitude, 5, units)
		if err != nil {
			return fetchedMsg{err: err}
		}
		return fetchedMsg{loc: &loc, data: data}
	}
}

func unitsOf(units string) (temp, wind, precip string) {
	if units == "imperial" {
		return "°F", "mph", "in"
	}
	return "°C", "km/h", "mm"
}

func pad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func formatDay(value string) string {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return t.Format("Mon 02 Jan")
}

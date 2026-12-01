package weather

import "testing"

func TestCondition(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{0, "Clear sky"},
		{2, "Partly cloudy"},
		{45, "Fog"},
		{63, "Rain"},
		{75, "Snow"},
		{95, "Thunderstorm"},
	}
	for _, tt := range tests {
		_, got := Condition(tt.code)
		if got != tt.want {
			t.Errorf("Condition(%d) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

func TestCompass(t *testing.T) {
	tests := []struct {
		degrees int
		want    string
	}{
		{0, "N"},
		{90, "E"},
		{180, "S"},
		{270, "W"},
		{350, "N"},
	}
	for _, tt := range tests {
		if got := Compass(tt.degrees); got != tt.want {
			t.Errorf("Compass(%d) = %q, want %q", tt.degrees, got, tt.want)
		}
	}
}

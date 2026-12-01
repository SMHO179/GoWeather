package weather

// Condition maps a WMO weather code to an icon and a short description.
func Condition(code int) (icon string, description string) {
	switch {
	case code == 0:
		return "☀️", "Clear sky"
	case code == 1:
		return "🌤️", "Mainly clear"
	case code == 2:
		return "⛅", "Partly cloudy"
	case code == 3:
		return "☁️", "Overcast"
	case code == 45 || code == 48:
		return "🌫️", "Fog"
	case code >= 51 && code <= 57:
		return "🌦️", "Drizzle"
	case code >= 61 && code <= 67:
		return "🌧️", "Rain"
	case code >= 71 && code <= 77:
		return "🌨️", "Snow"
	case code >= 80 && code <= 82:
		return "🌧️", "Rain showers"
	case code == 85 || code == 86:
		return "🌨️", "Snow showers"
	case code >= 95:
		return "⛈️", "Thunderstorm"
	default:
		return "❓", "Unknown"
	}
}

// Compass converts a wind direction in degrees into a compass point.
func Compass(degrees int) string {
	points := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	index := int((float64(degrees)+22.5)/45.0) % len(points)
	return points[index]
}

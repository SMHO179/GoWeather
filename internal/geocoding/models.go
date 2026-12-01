package geocoding

import "strings"

// Result is a single location returned by the Open-Meteo geocoding API.
type Result struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	Admin1    string  `json:"admin1"`
	Timezone  string  `json:"timezone"`
}

// Label returns a human friendly "City, Region, Country" style name.
func (r Result) Label() string {
	parts := []string{r.Name}
	if r.Admin1 != "" && !strings.EqualFold(r.Admin1, r.Name) {
		parts = append(parts, r.Admin1)
	}
	if r.Country != "" {
		parts = append(parts, r.Country)
	}
	return strings.Join(parts, ", ")
}

// Response is the envelope returned by the geocoding API.
type Response struct {
	Results []Result `json:"results"`
}

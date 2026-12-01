package geocoding

import "strings"

type Result struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	Admin1    string  `json:"admin1"`
	Timezone  string  `json:"timezone"`
}

// Label formats a location as "City, Region, Country".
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

type Response struct {
	Results []Result `json:"results"`
}

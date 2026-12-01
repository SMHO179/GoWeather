package weather

type Response struct {
	Timezone     string            `json:"timezone"`
	Current      Current           `json:"current"`
	CurrentUnits map[string]string `json:"current_units"`
	Daily        Daily             `json:"daily"`
	DailyUnits   map[string]string `json:"daily_units"`
}

type Current struct {
	Time                string  `json:"time"`
	Temperature2M       float64 `json:"temperature_2m"`
	RelativeHumidity2M  int     `json:"relative_humidity_2m"`
	ApparentTemperature float64 `json:"apparent_temperature"`
	Precipitation       float64 `json:"precipitation"`
	WeatherCode         int     `json:"weather_code"`
	SurfacePressure     float64 `json:"surface_pressure"`
	WindSpeed10M        float64 `json:"wind_speed_10m"`
	WindDirection10M    int     `json:"wind_direction_10m"`
}

type Daily struct {
	Time             []string  `json:"time"`
	WeatherCode      []int     `json:"weather_code"`
	Temperature2MMax []float64 `json:"temperature_2m_max"`
	Temperature2MMin []float64 `json:"temperature_2m_min"`
	Sunrise          []string  `json:"sunrise"`
	Sunset           []string  `json:"sunset"`
}

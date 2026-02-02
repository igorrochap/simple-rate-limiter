package config

type Config struct {
	BackendUrl          string
	Port                string
	Capacity            int
	RefillRatePerMinute int
}

func NewConfig(url string, port string, capacity int, rate int) *Config {
	return &Config{
		BackendUrl:          url,
		Port:                port,
		Capacity:            capacity,
		RefillRatePerMinute: rate,
	}
}

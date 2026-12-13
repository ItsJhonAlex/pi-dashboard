package host

type LoadAverage struct {
	OneMinute      float64
	FiveMinutes    float64
	FifteenMinutes float64
}

type Metrics struct {
	Hostname      string
	Platform      string
	CPUPercent    float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	MemoryPercent float64
	DiskUsed      uint64
	DiskTotal     uint64
	DiskPercent   float64
	TemperatureC  *float64
	LoadAverage   *LoadAverage
	UptimeSeconds uint64
}

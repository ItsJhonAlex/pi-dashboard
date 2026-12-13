package usecase

// HealthResult is the application-level result of a health check.
type HealthResult struct {
	Status string
}

// CheckHealth returns the current health status of the API process.
func CheckHealth() HealthResult {
	return HealthResult{Status: "ok"}
}

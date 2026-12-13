package container

type PublishedPort struct {
	PrivatePort uint16
	PublicPort  uint16
	Type        string
}

type ResourceUsage struct {
	CPUPercent       float64
	MemoryBytes      uint64
	MemoryLimitBytes uint64
	MemoryPercent    float64
}

type Container struct {
	ID        string
	Name      string
	Image     string
	State     string
	Status    string
	Ports     []PublishedPort
	Resources *ResourceUsage
}

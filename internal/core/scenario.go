package core

// Scenario 是一组 probes + rules 的编排单元。
type Scenario struct {
	Name        string
	Description string
	Probes      []Probe
	Rules       []Rule
}

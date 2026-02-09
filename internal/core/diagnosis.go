package core

import "time"

// Diagnosis 是一次 scenario 执行后的完整输出。
type Diagnosis struct {
	Scenario  string
	Timestamp time.Time
	Evidences []Evidence
	Findings  []Finding
}

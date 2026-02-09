package core

// FindingSeverity 是诊断结论的严重级别。
type FindingSeverity string

const (
	SeverityCritical FindingSeverity = "critical"
	SeverityWarning  FindingSeverity = "warning"
	SeverityInfo     FindingSeverity = "info"
)

// Finding 是规则输出的诊断结论。
type Finding struct {
	Severity    FindingSeverity
	Summary     string
	EvidenceRef []string
	Detail      string
	Suggestion  string
	Verify      string
}

// Rule 定义诊断规则接口。
type Rule interface {
	Name() string
	RequiredEvidence() []string
	Evaluate(evidences []Evidence) []Finding
}

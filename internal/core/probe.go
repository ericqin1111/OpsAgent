package core

import "context"

// Probe 定义只读证据采集器接口。
type Probe interface {
	Name() string
	EvidenceType() string
	Collect(ctx context.Context) ([]Evidence, error)
}

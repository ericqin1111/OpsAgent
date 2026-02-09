package core

import "time"

// Evidence 是探针采集到的结构化证据。
type Evidence struct {
	Type      string
	Timestamp time.Time
	Data      map[string]any
	Source    string
}

package domain

import (
	"time"
)

type Health struct {
	Status string
}

const healthStatusDegraded = "degraded"

func (h Health) OK() bool { return h.Status == "ok" }

func (h Health) Degraded() bool { return h.Status == healthStatusDegraded }

const statusDown = "down"

type OperatorHealth struct {
	DB         string
	Redis      string
	Auth       string
	Detail     HealthDetail
	Goroutines int
	HeapMB     uint64
}

type HealthDetail struct {
	DBLatencyMs    int64
	DBError        string
	RedisLatencyMs int64
	RedisError     string
	AuthLatencyMs  int64
	AuthError      string
	CheckedAt      time.Time
}

func (h OperatorHealth) Healthy() bool {
	return h.DB != statusDown && h.Redis != statusDown && h.Auth != statusDown
}

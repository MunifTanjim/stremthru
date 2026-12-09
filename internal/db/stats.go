package db

import "database/sql"

type PoolStats struct {
	MaxOpen           int     `json:"max_open"`
	Open              int     `json:"open"`
	InUse             int     `json:"in_use"`
	Idle              int     `json:"idle"`
	WaitCount         int64   `json:"wait_count"`
	WaitDurationMs    float64 `json:"wait_duration_ms"`
	MaxIdleClosed     int64   `json:"max_idle_closed"`
	MaxIdleTimeClosed int64   `json:"max_idle_time_closed"`
	MaxLifetimeClosed int64   `json:"max_lifetime_closed"`
}

func newPoolStats(s sql.DBStats) PoolStats {
	return PoolStats{
		MaxOpen:           s.MaxOpenConnections,
		Open:              s.OpenConnections,
		InUse:             s.InUse,
		Idle:              s.Idle,
		WaitCount:         s.WaitCount,
		WaitDurationMs:    float64(s.WaitDuration.Microseconds()) / 1000,
		MaxIdleClosed:     s.MaxIdleClosed,
		MaxIdleTimeClosed: s.MaxIdleTimeClosed,
		MaxLifetimeClosed: s.MaxLifetimeClosed,
	}
}

type Stats struct {
	Dialect  DBDialect   `json:"dialect"`
	Primary  PoolStats   `json:"primary"`
	Replicas []PoolStats `json:"replicas,omitempty"`
}

func GetStats() Stats {
	stats := Stats{
		Dialect: Dialect,
		Primary: newPoolStats(db.Stats()),
	}
	for _, replica := range db.replicas {
		stats.Replicas = append(stats.Replicas, newPoolStats(replica.Stats()))
	}
	return stats
}

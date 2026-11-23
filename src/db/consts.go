package db

import "time"

const (
	MaxOpenConns    = 25
	MaxIdlePoolSize = 5
	MaxConnLife     = 1 * time.Minute
)

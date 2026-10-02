package health

import "time"

const (
	StatusOK = "OK"
	StatusUp = "UP"

	DBCheckTimeout = 2 * time.Second
)

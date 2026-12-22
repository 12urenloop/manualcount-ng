package models

import "time"

type Team struct {
	Id          int8
	Name        string
	LastLapTime *time.Time
}

func (t *Team) TimeSinceLastLap() *time.Duration {
	if t.LastLapTime == nil {
		return nil
	}
	return new(time.Since(*t.LastLapTime))
}

type Lap struct {
	Team    *Team
	Time    time.Time
	Deleted bool
}

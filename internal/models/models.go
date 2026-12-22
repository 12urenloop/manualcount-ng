package models

import "time"

type Team struct {
	Id   int8
	Name string
}

type Lap struct {
	Team    *Team
	Time    time.Time
	Deleted bool
}

package models

type DelayQuery struct {
	Seconds     int  `form:"seconds"      binding:"required"`
	RandomDelay bool `form:"random_delay"`
}

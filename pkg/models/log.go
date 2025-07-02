package models

type LogRequest struct {
	Level    string `form:"level"`
	Duration string `form:"duration"`
}

package models

type LogEntry struct {
	IP     string
	Method string
	Path   string
	Status int
}

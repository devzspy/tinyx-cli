package model

import "time"

type Event struct {
	Type      string // "Redirect", "Password OK", "Password Failed"
	Location  string
	IP        string
	ASN       string
	Device    string
	Colo      string
	TLS       string
	HTTP      string
	Language  string
	Referrer  string
	Timestamp time.Time
}

type Analytics struct {
	LinkCode    string
	TotalEvents int
	UniqueIPs   int
	Countries   int
	Events      []Event
}

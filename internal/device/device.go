// Package device provides a model to define your device wich will be contected to a network
package device

import "time"

type Device struct {
	MacAddress   string
	CurrentIP    string
	HostName     string
	FriendlyName string
	FirstSeen    time.Time
	LastSeen     time.Time
	IsKnown      bool
}

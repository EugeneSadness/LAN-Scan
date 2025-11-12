// Package scanner provides models for description of scan event
package scanner

import "time"

type ScanEvent struct {
	ID        string
	DeviceMac string
	IPAddress string
	TimeStamp time.Time
}

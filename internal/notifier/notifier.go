// Package notifier
package notifier

import (
	"time"

	"github.com/google/uuid"
)

type NotificationInterface interface {
	IsNotification()
}

type Notification struct {
	ID        uuid.UUID
	Text      string
	TimeStamp time.Time
}

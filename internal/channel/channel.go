// Package channel
package channel

import (
	"github.com/EugeneSadness/LAN-Scan/internal/notifier"

	"github.com/google/uuid"
)

type NotificationChannel struct {
	ID       uuid.UUID
	Type     notifier.NotificationInterface
	Target   string
	IsActive bool
}

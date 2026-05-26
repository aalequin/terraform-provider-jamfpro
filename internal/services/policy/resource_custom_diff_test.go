package policy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckNotificationTypeRule(t *testing.T) {
	tests := []struct {
		name             string
		notification     bool
		notificationType string
		wantErr          bool
	}{
		{
			name:             "notification off, type empty - the original bug case, must be allowed",
			notification:     false,
			notificationType: "",
			wantErr:          false,
		},
		{
			name:             "notification off, type Self Service - must error (would drift)",
			notification:     false,
			notificationType: "Self Service",
			wantErr:          true,
		},
		{
			name:             "notification off, type Self Service and Notification Center - must error (would drift)",
			notification:     false,
			notificationType: "Self Service and Notification Center",
			wantErr:          true,
		},
		{
			name:             "notification on, type empty - must error",
			notification:     true,
			notificationType: "",
			wantErr:          true,
		},
		{
			name:             "notification on, type Self Service - allowed",
			notification:     true,
			notificationType: "Self Service",
			wantErr:          false,
		},
		{
			name:             "notification on, type Self Service and Notification Center - allowed",
			notification:     true,
			notificationType: "Self Service and Notification Center",
			wantErr:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkNotificationTypeRule(tt.notification, tt.notificationType)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

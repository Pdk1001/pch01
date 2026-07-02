package services

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
)

// AlarmNotificationService handles real-time alarm notifications
type AlarmNotificationService struct {
	natsConn *nats.Conn
	wsHub    interface{ BroadcastAlarm(interface{}) }
	sub      *nats.Subscription
}

// AlarmNotification represents an alarm notification message
type AlarmNotification struct {
	Type      string      `json:"type"`
	ID        int         `json:"id"`
	PLC       string      `json:"plc"`
	TagName   string      `json:"tag_name"`
	AlarmType string      `json:"alarm_type"`
	Priority  string      `json:"priority"`
	Message   string      `json:"message"`
	Value     string      `json:"value"`
	AlarmTime interface{} `json:"alarm_time"`
	IsActive  bool        `json:"is_active"`
	CreatedAt interface{} `json:"created_at"`
}

// NewAlarmNotificationService creates a new alarm notification service
func NewAlarmNotificationService(natsURL string, wsHub interface{ BroadcastAlarm(interface{}) }) (*AlarmNotificationService, error) {
	// Connect to NATS
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	service := &AlarmNotificationService{
		natsConn: nc,
		wsHub:    wsHub,
	}

	// Subscribe to alarm notifications
	if err := service.subscribeToAlarms(); err != nil {
		nc.Close()
		return nil, err
	}

	log.Printf("Alarm notification service initialized and subscribed to alarm.notification")
	return service, nil
}

// subscribeToAlarms subscribes to alarm notification messages
func (ans *AlarmNotificationService) subscribeToAlarms() error {
	var err error
	ans.sub, err = ans.natsConn.Subscribe("alarm.notification", ans.handleAlarmNotification)
	if err != nil {
		return err
	}

	log.Printf("Subscribed to alarm.notification for real-time updates")
	return nil
}

// handleAlarmNotification processes incoming alarm notifications
func (ans *AlarmNotificationService) handleAlarmNotification(msg *nats.Msg) {
	var notification AlarmNotification
	if err := json.Unmarshal(msg.Data, &notification); err != nil {
		log.Printf("Error unmarshaling alarm notification: %v", err)
		return
	}

	log.Printf("🔔 Received alarm notification: %s - %s [%s]",
		notification.PLC, notification.Message, notification.Priority)

	// Broadcast to WebSocket clients
	ans.wsHub.BroadcastAlarm(notification)
}

// Close closes the alarm notification service
func (ans *AlarmNotificationService) Close() {
	if ans.sub != nil {
		ans.sub.Unsubscribe()
	}
	if ans.natsConn != nil {
		ans.natsConn.Close()
	}
	log.Printf("Alarm notification service closed")
}

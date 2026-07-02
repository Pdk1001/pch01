package services

import (
	"encoding/json"
	"log"
	"time"

	"dashboard/config"
	"dashboard/models"

	"github.com/nats-io/nats.go"
)

// convertToInt64 safely converts various numeric types to int64 for DINT handling
func convertToInt64(value interface{}) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case float32:
		return int64(v)
	default:
		return 0
	}
}

// NATSClient handles NATS connectivity and data processing
type NATSClient struct {
	config            *config.Config
	conn              *nats.Conn
	sub               *nats.Subscription
	dataHandler       func(*models.DashboardData)
	isConnected       bool
	lastDashboardData *models.DashboardData // Cache last known state
}

// NewNATSClient creates a new NATS client
func NewNATSClient(cfg *config.Config) (*NATSClient, error) {
	return &NATSClient{
		config:      cfg,
		isConnected: false,
	}, nil
}

// SetDataHandler sets the callback function for processed data
func (nc *NATSClient) SetDataHandler(handler func(*models.DashboardData)) {
	nc.dataHandler = handler
}

// Start connects to NATS and begins subscription
func (nc *NATSClient) Start() error {
	log.Printf("Connecting to NATS server at %s", nc.config.NATS.URL)

	// Connect with options
	opts := []nats.Option{
		nats.Name("PCH01-Dashboard"),
		nats.ReconnectWait(nc.config.NATS.ReconnectWait),
		nats.MaxReconnects(nc.config.NATS.MaxReconnect),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("NATS reconnected to %s", nc.ConnectedUrl())
		}),
		nats.ClosedHandler(func(nc *nats.Conn) {
			log.Printf("NATS connection closed")
		}),
	}

	conn, err := nats.Connect(nc.config.NATS.URL, opts...)
	if err != nil {
		return err
	}

	nc.conn = conn
	nc.isConnected = true
	log.Printf("Successfully connected to NATS server")

	// Subscribe to PCH01 topic
	sub, err := nc.conn.Subscribe(nc.config.NATS.Subject, nc.handleMessage)
	if err != nil {
		return err
	}

	nc.sub = sub
	log.Printf("Subscribed to NATS subject: %s", nc.config.NATS.Subject)

	return nil
}

// Stop disconnects from NATS
func (nc *NATSClient) Stop() {
	if nc.sub != nil {
		nc.sub.Unsubscribe()
	}
	if nc.conn != nil {
		nc.conn.Close()
	}
	nc.isConnected = false
	log.Printf("NATS client stopped")
}

// GetStatus returns connection status
func (nc *NATSClient) GetStatus() bool {
	return nc.isConnected && nc.conn != nil && nc.conn.IsConnected()
}

// handleMessage processes incoming NATS messages
func (nc *NATSClient) handleMessage(msg *nats.Msg) {
	log.Printf("Received NATS message from subject: %s, size: %d bytes", msg.Subject, len(msg.Data))

	// Parse the PLC data
	var plcData models.PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		log.Printf("Error parsing NATS message: %v", err)
		return
	}

	log.Printf("Parsed PLC data for %s with %d tags", plcData.PLC, len(plcData.Tags))

	// Transform to dashboard data
	dashboardData := nc.transformPLCData(&plcData)

	log.Printf("Transformed dashboard data - VP1 status: %s, VP2 status: %s",
		dashboardData.Equipment.VP1.Status, dashboardData.Equipment.VP2.Status)

	// Send to data handler (WebSocket hub)
	if nc.dataHandler != nil {
		nc.dataHandler(dashboardData)
	} else {
		log.Printf("No data handler configured for NATS messages")
	}
}

// transformPLCData converts PLC data to dashboard format
func (nc *NATSClient) transformPLCData(plcData *models.PLCData) *models.DashboardData {
	dashboardData := &models.DashboardData{
		Timestamp:        time.Now(),
		PLC:              plcData.PLC,
		ConnectionStatus: "online",
		Tags:             plcData.Tags, // Include raw tags for array-based extraction
	}

	// Preserve previous shift performance data if we have it
	if nc.lastDashboardData != nil {
		dashboardData.Equipment.VP1.ShiftPerformance = nc.lastDashboardData.Equipment.VP1.ShiftPerformance
		dashboardData.Equipment.VP2.ShiftPerformance = nc.lastDashboardData.Equipment.VP2.ShiftPerformance
	}

	// Extract VP1 data
	var vp1Running, vp1Stopped bool

	if running, ok := plcData.Tags["VP1_Running"]; ok {
		if runBool, ok := running.(bool); ok {
			vp1Running = runBool
		}
	}

	if stopped, ok := plcData.Tags["VP1_Stopped"]; ok {
		if stopBool, ok := stopped.(bool); ok {
			vp1Stopped = stopBool
		}
	}

	dashboardData.Equipment.VP1.Status = models.GetStatusFromBooleans(vp1Running, vp1Stopped)

	if batchCount, ok := plcData.Tags["VP1_Production_Info[0]"]; ok {
		// Handle DINT values - they can come through as different numeric types
		switch v := batchCount.(type) {
		case int:
			dashboardData.Equipment.VP1.BatchCount = int64(v)
		case int32:
			dashboardData.Equipment.VP1.BatchCount = int64(v)
		case int64:
			dashboardData.Equipment.VP1.BatchCount = v
		case float64:
			dashboardData.Equipment.VP1.BatchCount = int64(v)
		case float32:
			dashboardData.Equipment.VP1.BatchCount = int64(v)
		}
	}

	// Extract VP2 data
	var vp2Running, vp2Stopped bool

	if running, ok := plcData.Tags["VP2_Running"]; ok {
		if runBool, ok := running.(bool); ok {
			vp2Running = runBool
		}
	}

	if stopped, ok := plcData.Tags["VP2_Stopped"]; ok {
		if stopBool, ok := stopped.(bool); ok {
			vp2Stopped = stopBool
		}
	}

	dashboardData.Equipment.VP2.Status = models.GetStatusFromBooleans(vp2Running, vp2Stopped)

	if batchCount, ok := plcData.Tags["VP2_Production_Info[0]"]; ok {
		// Handle DINT values - they can come through as different numeric types
		switch v := batchCount.(type) {
		case int:
			dashboardData.Equipment.VP2.BatchCount = int64(v)
		case int32:
			dashboardData.Equipment.VP2.BatchCount = int64(v)
		case int64:
			dashboardData.Equipment.VP2.BatchCount = v
		case float64:
			dashboardData.Equipment.VP2.BatchCount = int64(v)
		case float32:
			dashboardData.Equipment.VP2.BatchCount = int64(v)
		}
	}

	// Extract VP1 shift performance data (convert from milliseconds to seconds for Allen-Bradley timers)
	if morningRunning, ok := plcData.Tags["VP1_DS_Running_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(morningRunning); milliseconds != 0 {
			dashboardData.Equipment.VP1.ShiftPerformance.Morning.RunningSeconds = milliseconds / 1000
		}
	}

	if morningStopping, ok := plcData.Tags["VP1_DS_Stopped_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(morningStopping); milliseconds != 0 {
			dashboardData.Equipment.VP1.ShiftPerformance.Morning.StoppingSeconds = milliseconds / 1000
		}
	}

	if nightRunning, ok := plcData.Tags["VP1_NS_Running_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(nightRunning); milliseconds != 0 {
			dashboardData.Equipment.VP1.ShiftPerformance.Night.RunningSeconds = milliseconds / 1000
		}
	}

	if nightStopping, ok := plcData.Tags["VP1_NS_Stopped_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(nightStopping); milliseconds != 0 {
			dashboardData.Equipment.VP1.ShiftPerformance.Night.StoppingSeconds = milliseconds / 1000
		}
	}

	// Calculate VP1 efficiency percentages
	dashboardData.Equipment.VP1.ShiftPerformance.Morning.EfficiencyPercent = models.CalculateEfficiency(
		dashboardData.Equipment.VP1.ShiftPerformance.Morning.RunningSeconds,
		dashboardData.Equipment.VP1.ShiftPerformance.Morning.StoppingSeconds,
	)

	dashboardData.Equipment.VP1.ShiftPerformance.Night.EfficiencyPercent = models.CalculateEfficiency(
		dashboardData.Equipment.VP1.ShiftPerformance.Night.RunningSeconds,
		dashboardData.Equipment.VP1.ShiftPerformance.Night.StoppingSeconds,
	)

	// Extract VP2 shift performance data (convert from milliseconds to seconds for Allen-Bradley timers)
	if morningRunning, ok := plcData.Tags["VP2_DS_Running_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(morningRunning); milliseconds != 0 {
			dashboardData.Equipment.VP2.ShiftPerformance.Morning.RunningSeconds = milliseconds / 1000
		}
	}

	if morningStopping, ok := plcData.Tags["VP2_DS_Stopped_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(morningStopping); milliseconds != 0 {
			dashboardData.Equipment.VP2.ShiftPerformance.Morning.StoppingSeconds = milliseconds / 1000
		}
	}

	if nightRunning, ok := plcData.Tags["VP2_NS_Running_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(nightRunning); milliseconds != 0 {
			dashboardData.Equipment.VP2.ShiftPerformance.Night.RunningSeconds = milliseconds / 1000
		}
	}

	if nightStopping, ok := plcData.Tags["VP2_NS_Stopped_Timer.ACC"]; ok {
		if milliseconds := convertToInt64(nightStopping); milliseconds != 0 {
			dashboardData.Equipment.VP2.ShiftPerformance.Night.StoppingSeconds = milliseconds / 1000
		}
	}

	// Calculate efficiency percentages
	dashboardData.Equipment.VP2.ShiftPerformance.Morning.EfficiencyPercent = models.CalculateEfficiency(
		dashboardData.Equipment.VP2.ShiftPerformance.Morning.RunningSeconds,
		dashboardData.Equipment.VP2.ShiftPerformance.Morning.StoppingSeconds,
	)

	dashboardData.Equipment.VP2.ShiftPerformance.Night.EfficiencyPercent = models.CalculateEfficiency(
		dashboardData.Equipment.VP2.ShiftPerformance.Night.RunningSeconds,
		dashboardData.Equipment.VP2.ShiftPerformance.Night.StoppingSeconds,
	)

	// Cache this dashboard data for next iteration
	nc.lastDashboardData = dashboardData

	return dashboardData
}

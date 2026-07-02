# PLC Dashboard Development Strategy

## 📋 **Project Overview**

**Objective**: Create an independent web-based dashboard to display real-time PCH01 production data without disrupting existing PLC monitoring infrastructure.

**Core Principle**: Complete independence - dashboard can be developed, deployed, restarted, and updated without affecting PLC Monitor or Alarm Manager services.

---

## 🎯 **MVP (Minimum Viable Product) Scope**

### **Phase 1: Basic Real-Time Dashboard**
**Target Completion**: Week 1-2

#### **Core Features:**
- [ ] Real-time VP1 & VP2 status display (Running/Stopped)
- [ ] Live batch counters for both fillers
- [ ] Shift timing information (Morning/Night running vs. stopping times)
- [ ] Last update timestamp
- [ ] Connection status indicator

#### **Technical Foundation:**
- [ ] Go HTTP server with NATS client
- [ ] WebSocket connection for real-time updates
- [ ] Basic HTML/CSS/JavaScript frontend
- [ ] Responsive design for desktop and tablet

#### **Data Display:**
```
PCH01 Production Dashboard
├── VP1 Filler Status
│   ├── Status: [Running/Stopped] indicator
│   └── Batch Count: Live counter
├── VP2 Filler Status
│   ├── Status: [Running/Stopped] indicator
│   ├── Batch Count: Live counter
│   └── Shift Performance
│       ├── Morning: Running vs. Stopping time
│       └── Night: Running vs. Stopping time
└── System Status
    ├── Last Update: Timestamp
    └── Connection: Online/Offline
```

---

### **Framework Selection: Gin vs Beego**

#### **Why Gin Framework?**
- **✅ Lightweight & Fast**: Perfect for API + WebSocket services
- **✅ Simple Architecture**: Easy to understand and maintain
- **✅ Excellent Performance**: Minimal overhead for real-time applications
- **✅ Great for Microservices**: Ideal for independent dashboard service
- **✅ Large Community**: Extensive documentation and examples

#### **When to Use Beego Instead:**
- **Full MVC Applications**: Complex web apps with server-side rendering
- **Built-in Admin Interface**: Need administrative tools out of the box
- **ORM Requirements**: Heavy database operations with built-in ORM
- **Enterprise Features**: Need built-in session management, caching, etc.

#### **Decision Rationale:**
For our dashboard use case (real-time data display, WebSocket communication, static file serving), Gin provides the perfect balance of simplicity and performance without unnecessary overhead.

---

### **Service Structure (Gin Framework):**
```
dashboard/
├── main.go                 // Gin server setup + NATS client
├── config/
│   └── config.go          // Configuration management
├── handlers/
│   ├── websocket.go       // WebSocket hub and client management
│   ├── api.go            // REST API endpoints (future)
│   └── dashboard.go      // Dashboard route handlers
├── services/
│   ├── nats_client.go    // NATS subscription service
│   └── data_processor.go // Data transformation service
├── models/
│   └── dashboard.go      // Data structures and models
├── static/
│   ├── index.html        // Main dashboard page
│   ├── css/
│   │   └── dashboard.css // Styling
│   └── js/
│       ├── websocket.js  // WebSocket client
│       ├── dashboard.js  // Dashboard logic
│       └── utils.js      // Utility functions
└── README.md            // Service documentation
```

### **Data Flow Architecture:**
```
PCH01 PLC → PLC Monitor → NATS (plc.PCH01) → Dashboard Service (Gin) → WebSocket → Browser
                             ↓
                        Alarm Manager (unaffected)
```

### **Technology Stack:**
- **Backend Framework**: Gin (lightweight, high-performance Go web framework)
- **WebSocket**: gorilla/websocket for real-time communication
- **Message Bus**: NATS client for PLC data subscription
- **Frontend**: Vanilla HTML5/CSS3/JavaScript (MVP), Vue.js (future enhancement)
- **Deployment**: Single binary + static files

### **Configuration:**
```yaml
# config.yaml
server:
  port: 8080
  host: "localhost"
  gin_mode: "release"  # debug, release, test
  
nats:
  url: "nats://10.109.10.8:4222"
  subject: "plc.PCH01"
  reconnect_wait: 2s
  max_reconnect: 10

dashboard:
  update_interval: 500ms
  websocket_ping: 30s
  data_retention: "1h"  # Future: short-term history
  
logging:
  level: "info"
  format: "json"
  file: "dashboard.log"
```

---

## 📊 **Data Models**

### **Input Data (from NATS plc.PCH01):**
```json
{
  "timestamp": "2025-10-20T14:30:15.123Z",
  "plc": "PCH01",
  "tags": {
    "VP1_Production_info[0].ACC": 1245,
    "VP2_Production_info[0].ACC": 987,
    "VP2_Running": true,
    "VP2_Stopped": false,
    "VP2_Status_Time[0].ACC": 14400,
    "VP2_Status_Time[1].ACC": 3600,
    "VP2_Status_Time[6].ACC": 12000,
    "VP2_Status_Time[7].ACC": 7200
  }
}
```

### **Dashboard Data Model:**
```json
{
  "timestamp": "2025-10-20T14:30:15+02:00",
  "plc": "PCH01",
  "connection_status": "online",
  "equipment": {
    "vp1": {
      "batch_count": 1245,
      "status": "unknown"
    },
    "vp2": {
      "status": "running",
      "batch_count": 987,
      "shift_performance": {
        "morning": {
          "running_seconds": 14400,
          "stopping_seconds": 3600,
          "efficiency_percent": 80.0
        },
        "night": {
          "running_seconds": 12000,
          "stopping_seconds": 7200,
          "efficiency_percent": 62.5
        }
      }
    }
  }
}
```

### **WebSocket Message Format:**
```json
{
  "type": "data_update",
  "timestamp": "2025-10-20T14:30:15+02:00",
  "data": { ... dashboard data model ... }
}
```

---

## 🎨 **UI/UX Design Strategy**

### **Visual Design Principles:**
- **Industrial Theme**: Dark background, bright indicators for 24/7 viewing
- **High Contrast**: Easy reading in various lighting conditions
- **Color Coding**: Green (running), Red (stopped), Gray (unknown), Blue (information)
- **Responsive Layout**: Works on desktop monitors and tablets

### **Component Layout:**
```
+----------------------------------------------------------+
|  PCH01 Production Dashboard        [●] Online   14:30:15 |
+----------------------------------------------------------+
|                                                          |
|  ┌─────────────────┐    ┌─────────────────────────────┐ |
|  │   VP1 FILLER    │    │         VP2 FILLER          │ |
|  │                 │    │                             │ |
|  │  Status: [?]    │    │  Status: [●] RUNNING        │ |
|  │  Batches: 1245  │    │  Batches: 987               │ |
|  │                 │    │                             │ |
|  └─────────────────┘    │  ┌─────────────────────────┐ │ |
|                         │  │   SHIFT PERFORMANCE     │ │ |
|                         │  │                         │ │ |
|                         │  │  Morning: 80% (4h/1h)   │ │ |
|                         │  │  Night:   62% (3.3h/2h) │ │ |
|                         │  │                         │ │ |
|                         │  └─────────────────────────┘ │ |
|                         └─────────────────────────────┘ |
|                                                          |
+----------------------------------------------------------+
```

### **Status Indicators:**
- **Running**: Green circle (●) + "RUNNING" text
- **Stopped**: Red circle (●) + "STOPPED" text  
- **Unknown**: Gray circle (●) + "UNKNOWN" text
- **Offline**: Pulsing red indicator for connection issues

---

## 🚀 **Development Phases**

### **Phase 1: MVP Foundation (Week 1-2)**
#### **Backend Development:**
- [ ] Create dashboard service directory structure with Gin framework
- [ ] Implement NATS client service for plc.PCH01 subscription
- [ ] Create data transformation service (PLC tags → dashboard format)
- [ ] Build WebSocket hub using gorilla/websocket with Gin integration
- [ ] Implement Gin HTTP server with static file serving and API routes

#### **Frontend Development:**
- [ ] Create basic HTML structure for dashboard
- [ ] Implement WebSocket client connection
- [ ] Build real-time data display components
- [ ] Add responsive CSS for desktop/tablet
- [ ] Implement connection status monitoring

#### **Testing & Validation:**
- [ ] Test NATS connectivity and data reception
- [ ] Validate WebSocket real-time updates
- [ ] Test responsive design on multiple devices
- [ ] Verify independent operation (restart without affecting PLC Monitor)

### **Phase 2: Enhanced Features (Week 3-4)**
#### **Data Enhancements:**
- [ ] Add calculated metrics (efficiency percentages)
- [ ] Implement data validation and error handling
- [ ] Add timezone handling for local time display
- [ ] Create data history buffer (last hour)

#### **UI Improvements:**
- [ ] Add animated transitions for status changes
- [ ] Implement batch counter incremental updates
- [ ] Add timestamp formatting and auto-refresh
- [ ] Create mobile-friendly responsive layout

#### **Operational Features:**
- [ ] Add configuration management (ports, NATS settings)
- [ ] Implement logging for troubleshooting
- [ ] Create health check endpoints
- [ ] Add graceful shutdown handling

### **Phase 3: Advanced Analytics (Week 5-6)**
#### **Historical Data:**
- [ ] Implement short-term data retention
- [ ] Add trend charts for efficiency over time
- [ ] Create shift comparison views
- [ ] Add batch rate calculations

#### **Enhanced Monitoring:**
- [ ] Integration with alarm manager data
- [ ] Add performance alerts and notifications
- [ ] Create downloadable reports
- [ ] Implement user preferences/settings

---

## 🔧 **Development Environment Setup**

### **Prerequisites:**
- Go 1.19+ installed
- NATS server accessible at nats://10.109.10.8:4222
- PLC Monitor running and publishing to plc.PCH01
- Modern web browser for testing

### **Initial Setup Commands:**
```bash
# Create dashboard directory
mkdir dashboard
cd dashboard

# Initialize Go module
go mod init dashboard

# Install Gin framework and dependencies
go get github.com/gin-gonic/gin
go get github.com/gorilla/websocket
go get github.com/nats-io/nats.go
go get gopkg.in/yaml.v2

# Create directory structure (Gin-based)
mkdir -p config handlers services models static/css static/js
```

### **Development Workflow:**
1. **Backend First**: Get NATS connection and data transformation working
2. **Frontend Integration**: Build WebSocket connection and basic display
3. **Iterative Enhancement**: Add features incrementally with testing
4. **Independent Testing**: Ensure dashboard doesn't impact other services

---

## 📈 **Success Metrics**

### **Technical Metrics:**
- [ ] Real-time data updates (< 1 second latency)
- [ ] WebSocket connection stability (> 99% uptime)
- [ ] Independent operation (no impact on PLC Monitor/Alarm Manager)
- [ ] Responsive performance on target devices

### **Business Metrics:**
- [ ] Operator adoption and usage
- [ ] Reduced time to identify production issues
- [ ] Improved visibility into shift performance
- [ ] Enhanced decision-making capability

---

## 🔄 **Future Expansion Strategy**

### **Short-Term Enhancements:**
- Multiple PLC support (Retort1-6 dashboards)
- Mobile app development
- Advanced alerting and notifications
- Integration with existing systems

### **Long-Term Vision:**
- Full production analytics platform
- Predictive maintenance indicators
- Quality correlation analysis
- Enterprise reporting integration

---

## 📝 **Decision Log**

| Date | Decision | Rationale |
|------|----------|-----------|
| 2025-10-20 | Web-based dashboard over desktop app | Cross-platform access, easier deployment |
| 2025-10-20 | WebSocket for real-time updates | Better performance than polling |
| 2025-10-20 | Independent service architecture | Non-disruptive development and deployment |
| 2025-10-20 | Start with PCH01 only | Focus MVP scope, expand later |
| 2025-10-20 | Gin framework over Beego | Lightweight, perfect for API+WebSocket, better performance |
| 2025-10-20 | Vanilla JS for MVP, Vue.js for future | Simple start, upgrade path available |

---

## 📞 **Next Steps**

### **Immediate Actions:**
1. [ ] Review and approve this strategy document
2. [ ] Set up development environment
3. [ ] Create initial project structure
4. [ ] Begin Phase 1 backend development
5. [ ] Establish testing procedures

### **Ongoing Management:**
- Weekly progress reviews against phase milestones
- Continuous refinement of this strategy document
- User feedback collection and integration
- Performance monitoring and optimization

---

*This document will be updated as development progresses and requirements evolve.*
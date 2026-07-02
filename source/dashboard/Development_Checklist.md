# Dashboard Development Checklist

## 🎯 **Phase 1: MVP Foundation** (Week 1-2)

### **Project Setup**
- [ ] Create dashboard directory structure
- [ ] Initialize Go module and dependencies
- [ ] Set up development environment
- [ ] Create basic configuration system

### **Backend Core (Gin Framework)**
- [ ] Gin server implementation
  - [ ] Setup Gin router with middleware
  - [ ] Configure static file serving
  - [ ] Add CORS and logging middleware
  - [ ] Implement graceful shutdown
- [ ] NATS client service
  - [ ] Connect to nats://10.109.10.8:4222
  - [ ] Subscribe to plc.PCH01 topic
  - [ ] Handle connection errors and reconnection
  - [ ] Integrate with Gin context
- [ ] Data transformation service
  - [ ] Parse incoming PLC tag data
  - [ ] Transform to dashboard data model
  - [ ] Calculate efficiency percentages
  - [ ] Add data validation
- [ ] WebSocket handler (Gin integration)
  - [ ] WebSocket endpoint with Gin
  - [ ] Client connection management
  - [ ] Broadcast data updates to clients
  - [ ] Handle client disconnections gracefully
- [ ] API routes (future expansion)
  - [ ] Health check endpoint (/api/health)
  - [ ] System status endpoint (/api/status)
  - [ ] Configuration endpoint (/api/config)

### **Frontend Core**
- [ ] HTML structure
  - [ ] VP1 status display area
  - [ ] VP2 status and performance area
  - [ ] Connection status indicator
  - [ ] Responsive layout framework
- [ ] WebSocket client
  - [ ] Connect to dashboard WebSocket
  - [ ] Handle incoming data updates
  - [ ] Reconnection logic on failure
- [ ] Real-time display
  - [ ] Status indicators (Running/Stopped/Unknown)
  - [ ] Live batch counters
  - [ ] Shift performance metrics
  - [ ] Last update timestamp
- [ ] CSS styling
  - [ ] Industrial dark theme
  - [ ] High contrast colors
  - [ ] Responsive design for desktop/tablet

### **Testing & Validation**
- [ ] NATS data reception test
- [ ] WebSocket real-time updates test
- [ ] Browser compatibility test
- [ ] Independent operation test (restart without affecting other services)

---

## 🚀 **Phase 2: Enhanced Features** (Week 3-4)

### **Data Enhancements**
- [ ] Improved error handling and validation
- [ ] GMT+2 timezone conversion for timestamps
- [ ] Data history buffer (1 hour retention)
- [ ] Calculated metrics improvements

### **UI/UX Improvements**
- [ ] Animated status transitions
- [ ] Incremental batch counter updates
- [ ] Auto-refresh timestamp display
- [ ] Mobile-responsive layout

### **Operational Features**
- [ ] Configuration file management
- [ ] Structured logging system
- [ ] Graceful shutdown handling
- [ ] Performance monitoring

---

## 🔧 **Quick Setup Commands**

```bash
# Initial setup
cd "d:\Software Projects\opc_server"
mkdir dashboard
cd dashboard
go mod init dashboard

# Install Gin framework and dependencies
go get github.com/gin-gonic/gin
go get github.com/gorilla/websocket
go get github.com/nats-io/nats.go
go get gopkg.in/yaml.v2

# Create directory structure (Gin-based)
mkdir -p config handlers services models static/css static/js
```

---

## 📋 **Development Notes**

### **Key Files to Create (Gin Architecture):**
1. `main.go` - Gin server setup and entry point
2. `services/nats_client.go` - NATS subscription and data processing
3. `handlers/websocket.go` - WebSocket hub management with Gin
4. `handlers/dashboard.go` - Dashboard route handlers
5. `models/dashboard.go` - Data structures and models
6. `config/config.go` - Configuration management
7. `static/index.html` - Main dashboard page
8. `static/js/dashboard.js` - Frontend JavaScript logic

### **Testing Checklist:**
- [ ] Can connect to NATS server
- [ ] Receives data from plc.PCH01 topic
- [ ] WebSocket clients receive real-time updates
- [ ] Dashboard displays correct VP1/VP2 status
- [ ] Batch counters update in real-time
- [ ] Efficiency calculations are accurate
- [ ] Works on desktop and tablet browsers
- [ ] Dashboard restart doesn't affect PLC Monitor

### **Data Validation:**
- [ ] VP2_Running/VP2_Stopped status logic correct
- [ ] Batch count increments properly
- [ ] Shift time calculations accurate
- [ ] Timezone conversion working (GMT+2)

---

## 🎯 **Success Criteria**

### **MVP Complete When:**
- [ ] Dashboard shows real-time PCH01 data
- [ ] VP1 and VP2 status indicators work
- [ ] Batch counters update live
- [ ] Shift performance displays correctly
- [ ] Works independently of other services
- [ ] Responsive on desktop and tablet

### **Ready for Production When:**
- [ ] Stable WebSocket connections
- [ ] Error handling covers edge cases
- [ ] Performance meets requirements (< 1s latency)
- [ ] Documentation complete
- [ ] Testing validates all features

---

## 📞 **Current Status**

**Date**: October 20, 2025  
**Phase**: Strategy Documentation Complete  
**Next Step**: Begin Phase 1 project setup  

**Notes**: 
- Strategy document created and approved
- PCH01 data structure updated with batch count tags
- Ready to begin MVP development

---

*Update this checklist as development progresses*
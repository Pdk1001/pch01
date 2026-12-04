# Utilities & Resource Monitoring Documentation

**Timestamp:** 2026-10-20 08:10 SAST

This folder contains comprehensive documentation for tracking water, steam, gas, and compressed air usage across PCH01 production systems.

## 📋 Documentation Overview

### Phase 1: Water Usage Tracking (Complete)

**Start here:** [UTILITIES_WATER_PROJECT_SUMMARY.md](./UTILITIES_WATER_PROJECT_SUMMARY.md)  
Executive overview of the entire project, 4-phase implementation plan, and quick-start paths by role.

**Core Documents:**

1. **[WATER_USAGE_ANALYSIS.md](./WATER_USAGE_ANALYSIS.md)** (19.2 KB)
   - Deep analysis of existing water dosing in MN02_High_Speed_Tasks.L5X
   - Complete STL pseudocode for Utilities program
   - Data structure definitions (~40 tags)
   - Edge case handling and calibration procedures

2. **[UTILITIES_STL_IMPLEMENTATION_GUIDE.md](./UTILITIES_STL_IMPLEMENTATION_GUIDE.md)** (17.7 KB)
   - Step-by-step RSLogix 5000 implementation
   - **Copy-paste ready STL code** for 3 routines:
     - Pulse Detection
     - Boundary Rollover
     - Unit Conversion
   - Meter calibration walkthrough
   - HMI integration examples (FactoryTalk View SE, Panel View Plus, Web)

3. **[UTILITIES_SYSTEM_DIAGRAM.md](./UTILITIES_SYSTEM_DIAGRAM.md)** (17.6 KB)
   - ASCII data flow diagrams
   - Tag hierarchy and dependencies
   - Routine execution order
   - State machine examples
   - Error recovery procedures

4. **[UTILITIES_QUICK_REFERENCE.md](./UTILITIES_QUICK_REFERENCE.md)** (8 KB)
   - One-page operator/technician reference
   - Tag summary tables
   - Quick calibration procedure
   - Troubleshooting table

5. **[UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md](./UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md)** (15.8 KB)
   - Phase-by-phase implementation checklist
   - Phase 1: Core implementation
   - Phase 2: Time-based logic testing
   - Phase 3: HMI integration
   - Phase 4: Production deployment
   - Post-deployment monitoring schedule

## 🎯 Quick Navigation

**For Engineers:** Start with [UTILITIES_WATER_PROJECT_SUMMARY.md](./UTILITIES_WATER_PROJECT_SUMMARY.md) → [WATER_USAGE_ANALYSIS.md](./WATER_USAGE_ANALYSIS.md) → [UTILITIES_STL_IMPLEMENTATION_GUIDE.md](./UTILITIES_STL_IMPLEMENTATION_GUIDE.md)

**For Operations/Technicians:** [UTILITIES_QUICK_REFERENCE.md](./UTILITIES_QUICK_REFERENCE.md) + [UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md](./UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md)

**For Management:** [UTILITIES_WATER_PROJECT_SUMMARY.md](./UTILITIES_WATER_PROJECT_SUMMARY.md) (Section: 4-Phase Implementation Plan & Timeline)

**For System Design:** [UTILITIES_SYSTEM_DIAGRAM.md](./UTILITIES_SYSTEM_DIAGRAM.md) + [WATER_USAGE_ANALYSIS.md](./WATER_USAGE_ANALYSIS.md) (Section: Proposed Solution)

## 📦 File Structure

```
/docs/utilities/
├── README.md (this file)
├── UTILITIES_WATER_PROJECT_SUMMARY.md       (Executive overview, timeline)
├── WATER_USAGE_ANALYSIS.md                  (Technical deep-dive)
├── UTILITIES_STL_IMPLEMENTATION_GUIDE.md    (Implementation instructions + code)
├── UTILITIES_SYSTEM_DIAGRAM.md              (Architecture & diagrams)
├── UTILITIES_QUICK_REFERENCE.md             (Quick reference card)
└── UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md (Phase tracking)
```

## 🚀 Implementation Status

| Phase | Status | Document |
|-------|--------|----------|
| **Analysis & Design** | ✅ Complete | WATER_USAGE_ANALYSIS.md, UTILITIES_SYSTEM_DIAGRAM.md |
| **Implementation Ready** | ✅ Complete | UTILITIES_STL_IMPLEMENTATION_GUIDE.md |
| **Phase 1: Core Setup** | ⏳ Pending | UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md |
| **Phase 2: Testing** | ⏳ Pending | UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md |
| **Phase 3: HMI** | ⏳ Pending | UTILITIES_STL_IMPLEMENTATION_GUIDE.md (Section: HMI Integration) |
| **Phase 4: Deployment** | ⏳ Pending | UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md |

## 📝 Key Design Features

✅ **Pulse-counting architecture** — Detects rising edges, prevents double-counting  
✅ **Three-tier time windowing** — Daily, Weekly, Monthly with automatic snapshots  
✅ **Single calibration constant** — Easy meter adaptation (PULSE_TO_LITER_SCALE)  
✅ **Production-ready STL code** — Copy-paste into RSLogix 5000  
✅ **Comprehensive testing procedures** — Edge cases, DST handling, meter failures  
✅ **HMI platform agnostic** — Examples for FactoryTalk, Panel View, Web dashboards  

## 🔗 Related Documents

- **MN02_High_Speed_Tasks.L5X** — PLC program with existing water dosing logic (reference)
- **[DOCUMENTATION_INDEX.md](../DOCUMENTATION_INDEX.md)** — Master index of all PCH01 documentation
- **[docs/README.md](../README.md)** — Documentation folder overview

## 📞 Questions or Next Steps?

1. **Start Implementation:** See UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md Phase 1 section
2. **Understand Architecture:** See UTILITIES_SYSTEM_DIAGRAM.md
3. **Get Help Calibrating:** See UTILITIES_STL_IMPLEMENTATION_GUIDE.md "Meter Calibration" section
4. **Troubleshoot Issues:** See UTILITIES_QUICK_REFERENCE.md "Troubleshooting" table

---

**Last Updated:** 2026-10-20 08:10 SAST  
**Created By:** Copilot (Utilities Analysis & Documentation Task)  
**Status:** Analysis & design phase complete; ready for Phase 1 implementation

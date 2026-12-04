# Session 2026-11-03-03: Mixer Water Monitor

**Created:** 2026-11-03 14:50 SAST  
**Last verified:** 2026-11-03 14:50 SAST  
**Status:** Partial  
**Author:** PCH01 Engineering Team

---

## Executive summary

The local Water page now reads the mixing-tank counters and shows them in a compact monitor. Main Line is MN02 at 10.109.99.100 and has three mixers, not two. KS Line is 10.109.99.124 and has two mixers. Navigation matches the Filler 820 sidebar: Water expands to Monitor and Technical. Nothing was written to a controller and nothing was deployed.

## Decisions

- Use lifetime totals `MixerWaterTotal` on Main Line and `ks_water` on KS Line. Dose counters reset and are shown only as the current dose.
- Main Line usage is `MixerWaterUsage`. KS Line usage is `ks_water_usage`. Both are the controller's counts divided by 1,000, not a new liter conversion.
- Keep the utility-meter clock, scale, rate, and raw tag list on the Technical page. The header already shows the wall clock.
- Add further Water pages as sidebar sub-items, using the same expand-and-select pattern as machine pages.

## Open issues and blockers

- KS Mixer 1 pulse `vy21007_pulses` was held on, and its dose counter stayed at 100. The valve was closed.
- Main Line `Main_Line_Water_Pulse` stayed on. `MixerWaterTotal` still moved during monitoring, from 11,219,341 to at least 11,219,582, so a held pulse does not by itself prove the lifetime total is frozen.
- `Elapsed_Hours_Today` is still 0, so the utility-meter rate stays 0. Correcting that STL needs a maintenance window.
- Local dashboard and history service changes are not committed. Production at 10.109.10.8 was not touched.

## Exact next action

Watch a live fill on Monitor. If a dose counter advances, keep those tags. If it does not, inspect the physical pulse input before adding the totals to cost history.

## Controllers and tags

| Line | IP | Lifetime total | Mixers |
|------|----|----------------|--------|
| Main Line, MN02 | 10.109.99.100 | `MixerWaterTotal` / `MixerWaterUsage` | V51002, V52002, V53002 |
| KS Line | 10.109.99.124 | `ks_water` / `ks_water_usage` | VY21007, VY21012, pump PUMP21019 |

KS quantity tags are `vy21007_waterqty_actual.PV` and `.SP`, and the same pair for VY21012. There is no KS Line L5X export in this workspace. The mapping came from the HMI screens and a read-only tag browse.

## Files touched

- [source/unified_dashboard/mixers.go](../source/unified_dashboard/mixers.go)
- [source/unified_dashboard/water.go](../source/unified_dashboard/water.go)
- [source/unified_dashboard/web/js/utilities.js](../source/unified_dashboard/web/js/utilities.js)
- [source/unified_dashboard/web/js/shell.js](../source/unified_dashboard/web/js/shell.js)
- [source/unified_dashboard/web/index.html](../source/unified_dashboard/web/index.html)

# Session 2026-11-02-01: Water Utilities STL and Live Dashboard Page

**Created:** 2026-11-02 15:20 SAST  
**Last verified:** 2026-11-02 15:20 SAST  
**Status:** Interrupted  
**Author:** PCH01 Engineering Team

---

## Executive summary

The current Water Utilities STL was corrected for RSLogix 5000 v20 structured text, the controller taglist was aligned to that program, and a read-only Water page was added to the local Unified Dashboard. Live EtherNet/IP reads from MN02 at `10.109.99.100` returned moving pulse counts. The page is not deployed. The controller was not downloaded to.

## Operational status

Interrupted. The live page works locally. The last card-layout change was written but not visually rechecked before closeout.

## Objective and outcome

- Make `source/water_utilities_stl/utilities_program.st` verify in RSLogix structured text.
- Record every tag that program uses.
- Show the relevant live tags on the Unified Dashboard.

Outcome: STL source and taglist match the verified Logix constraints. The local dashboard page reads those tags. Historical storage is still not built.

## Decisions

- Use [utilities_program.st](../source/water_utilities_stl/utilities_program.st). Do not load [source/utilities_stl_program.st](../source/utilities_stl_program.st).
- Call `AOI_DateTimeNow` positionally: `AOI_DateTimeNow(Water_DateTimeNow, Water_Current_DateTime);`. Named `=>` arguments fail in this Logix ST.
- Read date members `.Year`, `.Month`, `.Day`, `.Hour`, `.Minute`, `.Second`, `.MicroSecond`. Do not use `.Da`, `.Mo`, or `.Yr`.
- Do not put `INT_TO_REAL` inside an ST expression. `DINT * REAL` promotes.
- `Water_Current_DateTime` is a `Date_Time_Structure`. `Water_DateTimeNow` is the AOI backing tag and has no date members.
- `Current_Week_of_Year` belongs only to the older draft. The current STL does not use an ISO week number. A month change is treated as the week rollover.
- Read MN02 at `10.109.99.100` slot 0. `10.109.93.100` was not reachable from this PC. Reads only. Do not download or write tags without an explicit maintenance window.
- Dashboard history remains pending. The page reads the controller directly and caches for 2 seconds.

## Files changed

This session:

- [source/water_utilities_stl/utilities_program.st](../source/water_utilities_stl/utilities_program.st) — positional AOI call, `.Day`/`.Month`, removed in-expression `INT_TO_REAL`.
- [source/water_utilities_stl/WATER_UTILITIES_TAGLIST.md](../source/water_utilities_stl/WATER_UTILITIES_TAGLIST.md) — tag creation guide for the current STL.
- [source/unified_dashboard/water.go](../source/unified_dashboard/water.go) — read-only snapshot. Default PLC `10.109.99.100`.
- [source/unified_dashboard/handlers.go](../source/unified_dashboard/handlers.go) — `GET /api/utilities/water`.
- [source/unified_dashboard/web/index.html](../source/unified_dashboard/web/index.html), [web/js/shell.js](../source/unified_dashboard/web/js/shell.js), [web/js/utilities.js](../source/unified_dashboard/web/js/utilities.js), [web/css/dashboard.css](../source/unified_dashboard/web/css/dashboard.css) — Plant → Water page. Last edit splits liters and pulse counts so cards do not wrap.
- [source/unified_dashboard/go.mod](../source/unified_dashboard/go.mod) and [go.sum](../source/unified_dashboard/go.sum) — `github.com/danomagnum/gologix v0.42.0-beta`.
- [docs/utilities/UNIFIED_DASHBOARD_WATER_INTEGRATION.md](../docs/utilities/UNIFIED_DASHBOARD_WATER_INTEGRATION.md) — live page noted; history service still pending.

Temporary reader `source/filler820_ethernetip_publisher/read_water_tags.go` was deleted after the read test.

The worktree also contains older untracked utilities, session-knowledge, and plant-dashboard files that were not part of this closeout's verified changes.

## Tests and verification

- **2026-11-02, read-only, this PC to MN02 `10.109.99.100:44818` slot 0.** First read showed clock `1999-05-27`, scale 0, one accumulated pulse, pulse held on. A second read showed the clock advancing.
- **Later the same day, same read-only path.** Clock had been set on the controller to `2026-11-02`. Scale was `1`. Raw pulses moved from 1 to 45, then the open page showed raw 46. Local API `GET /api/utilities/water` returned those live values.
- gologix large forward open fails on this PLC and falls back. Reads still succeed. `ProcessorSlot` does not exist on gologix v0.42; the path defaults to backplane slot 0.
- Local dashboard was still listening on port 9000 at closeout, process 45292. Static files are served from `web/` on each request, so the last JS/CSS edit does not need a Go rebuild.
- This does not prove a production deployment. `10.109.10.8` was not touched. The STL source was not downloaded to the controller.

## Open issues and blockers

- The card-layout edit has not been confirmed in the browser.
- The corrected STL must be re-pasted in RSLogix and verified there. Do not download while MN02 is in Run unless a maintenance window is explicit.
- `Elapsed_Hours_Today` is not calculated by the STL, so the rate stays 0 while that tag is 0.
- A held-on pulse does not create another edge until it falls and rises.
- The clock change from May 1999 to 2 November 2026 crossed a day and a month boundary, so week and month buckets are not a clean production baseline.
- PostgreSQL history, the water monitor service, and deployment are still pending.
- RSLogix was using path `10.109.93.100`. This PC could read `10.109.99.100`. Confirm which address is the controller before any future download.

## Exact next action

Refresh `http://localhost:9000/`, open Plant → Water, and confirm each card shows liters as the large value and the pulse count as the subtitle. Do not download the STL or write PLC tags.

## Worktree status

Dirty and uncommitted. No files were staged or committed at closeout.

## Detailed notes

- AOI source of truth: [L5K/AOI_DateTimeNow.L5X](../L5K/AOI_DateTimeNow.L5X). `Ref_Out` is a required InOut `Date_Time_Structure`. The AOI help text does not match the MOV member names.
- `PULSE_TO_LITER_SCALE` is a controller tag. It was 0 on the first read and 1 on the later read, so liters then equal pulses.
- Week logic does not use `Current_Week_of_Year`. Rung 2 treats a month change as the week rollover and sets `Last_Week_Snapshot` to `.Day`.

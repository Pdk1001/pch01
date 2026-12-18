# Session 2026-12-17-01: Real-Data Dashboard and Publisher Fix
**Created:** 2026-12-17 08:30 SAST  
**Last verified:** 2026-12-18 07:38 SAST  
**Status:** Partial. Local changes committed and pushed. Nothing was deployed.  
**Author:** PCH01 Engineering Team

---

## Executive summary

The unified dashboard now shows only real data. The mock-data fallback is gone. Analytics and Reporting are rebuilt on the real tables, and `production_metrics` is no longer read, because it only ever held seed rows. Those seed rows were the cause of the HMPS page showing STALE with a total counter of 98,700 and a last update of 2026-09-30. All seven `init.sql` seed rows were removed from `init.sql` and from the local databases. During the session the VP1 publisher crashed after a short network drop to the VP controller. The crash was traced to a nil client after a failed reconnect, then fixed and tested. The VP fallback without live NATS now shows OFFLINE and a correct pouches/hr rate. A read-only check of .8 found its HMPS publisher running but publishing empty messages, which is why the production tracker has logged no HMPS stops since 2026-09-04. The HMPS page now shows the product type and carton format from controller tags, and HMPS Analytics includes the current production day from live controller timers. On 2026-12-18 the Reporting page gained a shift picker (any past shift), CSV export and a print-to-PDF layout, and stop lists now include stops that run across a shift change. The first local HMPS daily report was written at 07:08 that morning. No controller writes. Nothing on 10.109.10.8 or .11 was touched.

## Objective and outcome

- **Objective:** Remove the dashboard mock-data fallback. Rewrite Analytics and Reporting on the real tables.
- **Outcome:** Done. Dashboard and `init.sql` in `27caa8b`, publisher fix in `76a8803`, VP fallback fix in `f3b0ea6`, HMPS product display in `35eeddf`, `HMPS_CURRENT_RECIPE` tag fix in `809c396`, HMPS live-day analytics and page fixes in `9652d07`, report shift picker, exports and stop overlap in `e74f3eb`. All pushed to `origin` and `pch01`.

## Decisions

- An unreachable database returns an error. The dashboard no longer makes up figures.
- Fillers and HMPS without live NATS data show OFFLINE with no total counter, because only the controller provides it. Last updated is the time of the last NATS message, or "—".
- Reporting uses the plant shift (07:00 to 19:00 and 19:00 to 07:00, Africa/Johannesburg). `?date=YYYY-MM-DD&shift=DAY|NIGHT` picks a shift, named by the date it starts on; without them it is the current shift. Shifts not yet started are refused (400). Fillers and VP read the `shift_summaries` row starting at the shift's start (the monitors keep one row per shift). HMPS reads its production day's `hmps_daily_reports` row (`ds_`/`ns_` columns), or the live `HMPS_DS_`/`HMPS_NS_` timers for the current production day until that row exists.
- Stop lists (report and dashboard, all machines) include every stop that overlaps the period. A stop with no end that started before the period counts only if it is the newest stop logged and started within 24 h, because trackers that stop leave stops open (local HMPS event 34 from 2026-12-15).
- Report exports are built in the browser: CSV (UTF-8 with BOM, formula-like cells prefixed with an apostrophe) and PDF through the print dialog with a report-only A4 layout. No server-side PDF library.
- Analytics reports availability and MTBF only. Performance, quality, OEE and targets are null, with notes, because no source records them. Filler stops are FAULT events. VP stops are `SUM(stoppage_count)`. HMPS uses `hmps_daily_reports` (idle time counts as not running) plus tracker events.
- `init.sql` has no seed `INSERT`s. New databases start empty.
- Without live NATS, VP1/VP2 also show OFFLINE with the last NATS time. Their fallback rate is pouches per hour of running time from the open shift row (started within 13 h), the same calculation as the live path. The page still shows "—" for the rate of any OFFLINE machine.
- HMPS has no product code or SKU in the controller. "Product running" is two settings: product type `Recipe_Indicator` (1 Jelly, 2 Gravy, 4 Soup, 8 Pâté, from the HMI's `Recipe_Selector`) and carton format `Current_Product` (index into `Recipes[0..20]`; names 0 "265x165x60 High", 1 "220x165x60 High", 2 "220x165x50 High", 3 "spare1", rest empty). The names live in `machines.json` because gologix cannot read the STRING `Current_Recipe.Name`.
- HMPS Analytics adds the current production day (since 07:00) from the live `HMPS_DS_`/`HMPS_NS_` running, idle and down timers plus the tracker's stops since 07:00, marked `live_from` and labelled on the page. HMPS.L5K shows the controller clears both shifts' timers for the new day at 07:00, and the day is skipped once it has a daily report, so nothing is counted twice.
- Analytics shows a target only next to a measured figure. The header date uses a 4-digit year.
- `HMPS_CURRENT_RECIPE` is published as an Integer. It is an INT copy of `Recipe_Indicator`, and downtime_tracker uses it for the recipe name in `hmps_daily_reports` ("Unknown" while it was disabled).
- gologix_publisher reconnects at the start of each poll when it has no client, and skips the poll if that fails. Startup behaviour is unchanged: it still exits if the first connection fails.

## Files changed

- `source/unified_dashboard/aggregator.go`, `models.go`, `main_test.go`, new `reports.go`; `web/js/analytics.js`, `dashboard.js`, `reporting.js` (`27caa8b`)
- `docker/postgres/init.sql`: seed `INSERT`s removed (`27caa8b`)
- `source/gologix_publisher/pkg/engine/publisher.go`, new `publisher_test.go` (`76a8803`)
- `source/unified_dashboard/aggregator.go`, `main_test.go`: VP fallback status, rate and shift row (`f3b0ea6`)
- `source/hmps_ethernetip_publisher/config/tags.csv` (adds `HMPS_CURRENT_PRODUCT`), `source/unified_dashboard/config/machines.json`, `models.go`, `aggregator.go`, `main_test.go`, `web/js/dashboard.js`: HMPS product display (`35eeddf`)
- `source/hmps_ethernetip_publisher/config/tags.csv`: `HMPS_CURRENT_RECIPE` enabled as Integer (`809c396`)
- `source/unified_dashboard/reports.go`, `models.go`, `main_test.go`, `web/js/analytics.js`, `web/js/shell.js`: HMPS live-day analytics, page fixes (`9652d07`)
- `source/unified_dashboard/reports.go`, `aggregator.go`, `handlers.go`, `models.go`, `main_test.go`, `web/index.html`, `web/css/dashboard.css`, `web/js/reporting.js`, `web/js/shell.js`: report shift picker, CSV and PDF export, stop overlap (`e74f3eb`)
- Local Docker only, not in git: 5 seed rows deleted from `production_metrics` (filler820 3, filler_rebuilt 1, hmps 1) and 2 from `pch01_production.shift_summaries` (ids 1 and 2, lowercase `vp1`/`vp2`, 2026-09-30). Each delete was guarded by a row count.

## Tests and verification

- `go vet` and `go test` pass for `unified_dashboard` and `gologix_publisher/pkg/engine`. New tests: `TestCurrentPlantShift`, `TestPeriodTotals`, `TestMTBFTrend`, `TestPollSurvivesFailedReconnect`, `TestPerHour`, `TestTagLabel`, `TestProductionDayStart`, `TestPeriodTotalsPlus`, `TestParseShift`. `node --check` passes for the three page scripts.
- Analytics was checked against SQL over 30 days. Filler 820: availability 20.5%, MTBF 2.0 h. Filler Rebuilt: 7.1%. VP1: 41.1%, 72 stops. VP2: 23.9%, 137 stops. HMPS: null, because local `hmps_daily_reports` is empty.
- A copy of the dashboard with no NATS on :9099 showed fillers and HMPS OFFLINE with no counter. VP fell back to shift rows and listed 32 and 35 stops.
- 2026-12-17 12:58 SAST: live dashboard on :9000 showed HMPS IDLE, 1,638 cases in the shift, total counter 1,393,163.
- 2026-12-17 15:06 SAST: VP1 publisher panicked (nil pointer in `BuildNATSMessage`) after a 10 s reconnect timeout to 10.109.99.120. VP2 reconnected in 2 s.
- 2026-12-17 15:12 SAST: both VP publishers run the fixed build. The dashboard shows VP1 and VP2 RUNNING with fresh data.
- 2026-12-17 15:16 SAST: a dashboard copy with no NATS (:9099) showed VP1 OFFLINE, 18,367 pouches, 267 min running, 119 min stopped, 69.2%, 4,124.3 pouches/hr (matches SQL; the old fallback gave about 68.5). VP2: 4,338.6 pouches/hr.
- 2026-12-17 15:21 SAST, read-only on .8: a subscribe-only client (scratchpad `natspeek`, checked first on local NATS) listened to `plc.>` on `nats://10.109.10.8:4222` for 30 s. `plc.HMPS` arrives once a second, but every message is `{"topic":"plc.HMPS","timestamp":…,"tags":{}}`. The local publisher reading the same controller over eCatcher sends 180 tags. `plc.Filler820`, `plc.FillerRebuilt`, `plc.PCH01` and `plc.Retort1`–`6` all publish with data.
- 2026-12-17 15:24 SAST, read-only on .8: tracker `:8085/api/health` is healthy, `/api/downtime/recent` is empty, and event 33 (2026-03-30) is still open. NATS monitoring on `:8222` did not answer.
- 2026-12-17 15:18 SAST: live dashboard on :9000 runs `f3b0ea6`. All five machines live; VP1 4,103 and VP2 4,270 pouches/hr.
- 2026-12-17 15:28 SAST: local HMPS publisher restarted with 22 tags, no read errors. HMPS API returned product type Jelly (`RECIPE_INDICATOR` 1) and carton 265x165x60 High (`Current_Product` 0). Fillers and VP return no product fields.
- 2026-12-17 15:31 SAST: local HMPS publisher restarted with 23 tags, no read errors. `HMPS_CURRENT_RECIPE` = 1 (Good), matching `RECIPE_INDICATOR`.
- 2026-12-17 15:50 SAST: local `hmps_daily_reports` has 0 rows. The tracker writes one only at the 07:00 night-to-day change, and it has never run with live HMPS data at 07:00 (2026-12-15 start 08:25; eCatcher down at 07:00 today).
- 2026-12-17 15:57 SAST: HMPS Analytics returned availability 76.6%, MTBF 1.13 h, 6.75 h running, 6 stops, `live_from` 07:00. Live tags: DS running 24,323 s, idle 4,285 s, down 3,156 s, NS 0; 6 tracker stops since 07:00. Both match.
- 2026-12-18 07:08 SAST: the local tracker saw the night-to-day change and wrote `hmps_daily_reports` for 2026-12-17 (Gravy; DS 2,777 cases, NS 3,022; running 32,657 + 30,257 s; running, idle and down add up to 24.0 h).
- 2026-12-18 07:16 SAST: HMPS Analytics showed 17.5 h running, 72% availability, 10 stops: the 2026-12-17 report plus about 9 minutes of today's live idle and down time.
- 2026-12-18 07:27 SAST: report API checked for all five machines. HMPS 2026-12-17 DAY: 2,777 cases, 75.6%, 61 min down, 9 stops (daily report). VP1 2026-12-17 DAY: 32,528 pouches, 77.2%, 113 stops. Current HMPS day shift lists the open 06:44 stop (missing before). Event 34 shows only in the 2026-12-15 DAY shift. Future shift, bad date and bad shift type return 400 with a reason.
- 2026-12-18 07:32 SAST: a PDF export printed every view (dashboard first). Fixed: print CSS no longer overrides the views' `display`; the stop table may split across pages with repeated headings.
- 2026-12-18 07:38 SAST: headless Edge (throwaway profile in the scratchpad) printed the HMPS 2026-12-17 DAY report to PDF: 2 pages, only that shift's figures and its 9 stops. CSV cell escaping and file naming checked in Node.

## Open issues and blockers

- The page hides the rate of OFFLINE machines, so the VP fallback's shift-average rate is visible only in the API.
- The fixed gologix_publisher is not deployed. Check which version runs in production before relying on it there.
- gologix_publisher still exits if the controller is unreachable at startup.
- Local `hmps_daily_reports` has one row (2026-12-17). Earlier days have no HMPS figures in Analytics or Reporting.
- Today's local DAY shift rows opened at 08:48, not 07:00, so today's shift figures are partial.
- The HMPS controller needs the Talk2m eCatcher VPN. The HMPS publisher lost it at 08:48 and was restarted at 12:54.
- Not checked: whether `.11` databases hold the same seed rows (read-only check).
- **.8 HMPS publisher publishes empty messages.** `hmps_ethernetip_publisher` skips any tag chunk whose read fails and still publishes ([main.go](../source/hmps_ethernetip_publisher/main.go), `pollAndBuild`). With every read failing, messages carry no tags, so the .8 tracker sees no stop signals. Most likely .8 has no route to 192.168.1.113 (reachable here only through Talk2m eCatcher). Not confirmed: the publisher log, version, config and a route test from .8 need someone on .8. A fix needs a VPN or route from .8 to the HMPS controller, which is a network change on .8.
- The .8 VP feed (`plc.PCH01`) is not the repo's gologix_publisher: bare values, per-day shift arrays (e.g. `VP1_DS_Pouches[16]`), a `plc` field and no `machine` field. The reconnect fix (`76a8803`) does not apply to it as is. Which program publishes it is unknown.
- The .8 clock is about 4 minutes ahead of the development PC (HMPS timestamps 15:25 at local 15:21).
- The HMPS recipe names in `machines.json` come from the 2026-12-08 export. A recipe renamed on the HMI needs a config edit.
- HMPS history builds up one daily report per morning only while the HMPS publisher, tracker and eCatcher run across 07:00.
- Between 07:00 and the controller's reset (07:08 on 2026-12-18), the live HMPS timers still hold the previous day. HMPS Analytics counts them as the new day, and the new day shift's report shows the previous day shift's figures. Not fixed.
- The report CSV uses commas. Excel set to a `;` list separator opens it in one column; Data → From Text/CSV reads it.
- The HMPS timers for today summed to 8 h 49 min at 15:57, about 8 minutes short of the time since 07:00. The controller's clock or changeover is about 8 minutes off from the development PC.
- Carried forward: the .8 HMPS tracker also needs the unwrap fix; Filler 820 `LastACC` PLC bug; publishers default to production NATS; the water STL is not downloaded and pulse inputs are held.

## Exact next action

On .8, with someone who has access: read the HMPS publisher log for read errors and test the route from .8 to 192.168.1.113. Identify the program that publishes `plc.PCH01` there.

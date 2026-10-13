# Local VP1/VP2 Monitoring and Dashboard Corrections

**Created:** 2026-10-12 14:57 SAST  
**Last verified:** 2026-10-12 14:57 SAST  
**Status:** Complete  
**Author:** PCH01 Engineering Team

---

## Executive Summary

Completed and locally verified the VP1/VP2 Unified Dashboard correction work. The local dashboard now presents live pouch metrics with correct units and timer conversion, isolates VP1 and VP2 payloads on their shared NATS topic, avoids publishing partial zero payloads after PLC read failures, refreshes without the loading-overlay flicker, and includes persisted stoppage data in the dashboard response. The local `pch01_monitor` was rebuilt for current wrapped publisher payloads, safe VP1/VP2 message merging, and schema migration support.

No production server, production database, production executable, or production configuration was modified.

## Operational Status

**Complete for the implemented local monitoring corrections.**

The local dashboard, read-only VP1/VP2 publishers, Docker NATS/PostgreSQL stack, and local monitor were running during the verification documented in the active ledger. The local `downtime_events` table is ready, but no event row had yet been generated because the monitor started while VP2 was already stopped.

## Objective and Outcome

### Objective

Build and validate the local VP1/VP2 monitoring path before any future deployment to server `.11`, with reliable live values, correct pouch-specific presentation, no intermittent zero contamination, no refresh flicker, and dashboard stoppage integration.

### Outcome

- VP1 and VP2 report pouches and pouches/hr rather than cans or pouches/min.
- PLC millisecond timers are converted to minutes for API use and displayed as `HH:MM`.
- Total counters are not fabricated when no all-time source tag exists.
- Shared `plc.PCH01` messages are filtered and merged by machine identity.
- Failed PLC reads no longer publish partial zero-initialized payloads.
- Background refreshes no longer show the global loading overlay.
- `DashboardResponse` includes stoppage records from the local `downtime_events` table.
- The local monitor accepts current wrapped gologix payloads, normalizes machine IDs, merges VP1/VP2 state, and migrates required local columns idempotently.
- VP2 was explicitly verified through the same live path and dashboard stoppage integration.

## Decisions

- Keep all work local until the dashboard, monitor, persistence, reporting, and stoppage rendering are fully validated.
- Treat `10.109.10.8` as live production and do not deploy or modify it without explicit authorization and a maintenance window.
- Keep stoppage creation transition-based: a row is created only after an observed running-to-stopped transition; no synthetic row is created when the monitor starts while a machine is already stopped.
- Continue using the repository-visible ledger and timestamped session records for context preservation.

## Files Changed

Implementation and test changes:

- `source/unified_dashboard/aggregator.go`
- `source/unified_dashboard/models.go`
- `source/unified_dashboard/main_test.go`
- `source/unified_dashboard/config/machines.json`
- `source/unified_dashboard/web/js/dashboard.js`
- `source/unified_dashboard/web/js/shell.js`
- `source/gologix_publisher/pkg/opcua/client.go`
- `source/pch01_monitor/main.go`
- `source/pch01_monitor/main_test.go`
- `source/pch01_monitor/config/local.json`

Context and documentation changes already present in this worktree:

- `master.md`
- `REVISIONS.md`
- `DOCUMENTATION_INDEX.md`
- `.github/prompts/New Session.prompt.md`
- `.github/prompts/Session Closeout.prompt.md`
- `.instructions.md`
- `docs/CONTEXT_PRESERVATION_CAPABILITY_ASSESSMENT.md`
- `sessions/README.md`

## Tests and Verification

Verified at **2026-10-12 14:57 SAST** on the development machine:

- `go test ./...` in `source/unified_dashboard` — passed.
- `go test ./...` in `source/pch01_monitor` — passed.
- `go test ./...` in `source/gologix_publisher` — passed.
- `git diff --check` — passed; Git reported only expected LF/CRLF conversion warnings.
- Local live endpoints and local service state were previously verified as recorded in `master.md`.

These checks verify the local development workspace only and do not establish production deployment status.

## Open Issues and Blockers

1. A real running-to-stopped transition still needs to be observed locally for VP1 or VP2.
2. The resulting `downtime_events` row must be confirmed in PostgreSQL and through `/api/machines/vp1/dashboard` or `/api/machines/vp2/dashboard`.
3. Browser rendering of a real stoppage row still needs confirmation.
4. `GetMachineReporting` and the broader reporting fallback still contain older schema references, including `pouches_produced`, `pouches_end`, and related legacy fields.

## Exact Next Action

Reconcile the remaining local reporting queries with the migrated `pch01_monitor` schema, then observe a real VP1 or VP2 running-to-stopped transition and verify database persistence, dashboard API output, and browser rendering.

## Worktree Status

The worktree remains dirty with the implementation, configuration, and context-preservation changes listed above. No files were staged or committed by this closeout.


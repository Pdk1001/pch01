# VP1/VP2 Downtime Entry Station Plan (Industrial PC)

Status: Draft for immediate execution
Date: 2026-07-21
Scope: Volpak 1 and Volpak 2 downtime category/reason entry using the legacy downtime page.

## Goal
Use the new Windows industrial PC as an operator-facing downtime reason entry station for VP1/VP2, using the legacy dashboard downtime page (not the unified dashboard).

## Important Technical Constraint
The legacy downtime page calls the downtime API on port 8083 using the same hostname as the page.
- Code reference: [source/dashboard/static/js/downtime.js](source/dashboard/static/js/downtime.js#L7)

This means:
- If the page is served from host X, it will call host X:8083 for API requests.
- Running the dashboard on the industrial PC will make it call the industrial PC on 8083.

## Recommended Topology (Safe)
Industrial PC should be browser-only for this phase.

- Production server (10.109.10.8):
1. Runs PCH01 downtime tracker API on 8083.
2. Runs legacy dashboard web service on 8081.

- Industrial PC:
1. Opens only the legacy downtime URL from the server.
2. Does not run a second downtime tracker instance.

Operator URL:
- http://10.109.10.8:8081/#downtime

Why this is safest:
- Single writer path to downtime database.
- No duplicate NATS subscribers writing the same downtime events.
- No behavior change to existing production data flow.

## Do Not Do
- Do not run another VP1/VP2 downtime tracker instance on the industrial PC while server tracker is running.
- Do not run dual writer instances against the same production downtime database.

Related config reference:
- [source/downtime_tracker/pch01_config.json](source/downtime_tracker/pch01_config.json)

## Commissioning Checklist
1. Confirm server downtime API health:
- GET http://10.109.10.8:8083/api/health

2. Confirm server downtime endpoints:
- GET http://10.109.10.8:8083/api/downtime/reasons
- GET http://10.109.10.8:8083/api/downtime/active
- GET http://10.109.10.8:8083/api/downtime/pending

3. Confirm legacy dashboard availability:
- Open http://10.109.10.8:8081/
- Switch to Downtime Tracking tab

4. On industrial PC:
- Create desktop shortcut to http://10.109.10.8:8081/#downtime
- Configure browser startup to reopen this URL after reboot
- Optional: kiosk/fullscreen mode

5. Functional test with operations:
- Trigger a controlled stoppage simulation (or use live pending event)
- Enter category, reason, operator name
- Verify row moves from pending/unacknowledged to acknowledged in UI

## Shift-Start Operator SOP
1. Open the downtime station URL.
2. Keep the Downtime Tracking page visible.
3. When a stoppage requires reason entry, click Enter Reason.
4. Select category and reason.
5. Enter operator name and submit.
6. Verify the event is acknowledged in the history table.

## If Dashboard Is Not Yet Running On Server
Two options exist:

Option A (preferred): deploy/start legacy dashboard on the server so API host matching stays native.
- Dashboard service code: [source/dashboard/main.go](source/dashboard/main.go)

Option B (temporary): run dashboard on industrial PC only if API base is changed to server host.
- Requires small code/config change in [source/dashboard/static/js/downtime.js](source/dashboard/static/js/downtime.js#L7)
- Do this only in a planned update to avoid accidental API target mismatch.

## Acceptance Criteria
- Industrial PC can continuously display and use the legacy downtime page.
- VP1/VP2 downtime reasons can be entered by operators without developer assistance.
- No duplicate downtime events are created from parallel tracker instances.
- Operations can complete reason entry workflow for all stoppages requiring acknowledgment.

## Next Follow-On
After this stabilizes, proceed with controlled transition plan toward unified dashboard parity for downtime workflows.

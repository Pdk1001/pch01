// ============================================================
// Reporting.js — Shift Summaries & Reports
// ============================================================

class Reporting {
    static render(data, machineId) {
        const container = document.getElementById('reportContent');
        container.innerHTML = '';

        // "—" where the shift has no real source, rather than a zero that
        // reads like a measurement.
        const shift = data.shift_data_available;
        const dash = '—';
        const produced = shift ? API.fmtNum(data.produced_count || 0) : dash;
        const target = data.target_count == null ? dash : API.fmtNum(data.target_count);
        const uptime = shift ? `${Math.round(data.uptime_percent || 0)}%` : dash;
        const downtime = shift ? (data.downtime_minutes || 0) : dash;
        const unit = data.count_unit || '';

        const html = `
            <div style="background-color: var(--color-bg-light); padding: var(--spacing-lg); border-radius: var(--border-radius-lg);">
                <h3>Shift Information</h3>
                <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--spacing-lg); margin-top: var(--spacing-lg);">
                    <div>
                        <div class="metric-label">Shift Type</div>
                        <div style="font-size: 18px; margin-top: 8px;">${data.shift_type || 'DAY'}</div>
                    </div>
                    <div>
                        <div class="metric-label">Shift Start</div>
                        <div style="font-size: 14px; margin-top: 8px; font-family: monospace;">
                            ${API.fmtDate(data.shift_start)} ${API.fmtTime(data.shift_start)}
                        </div>
                    </div>
                </div>

                <h3 style="margin-top: var(--spacing-xl);">Production Metrics</h3>
                ${shift ? '' : '<div style="margin-top: 8px; color: var(--color-text-secondary); font-size: 12px;">No shift figures recorded for this shift.</div>'}
                <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--spacing-lg); margin-top: var(--spacing-lg);">
                    <div class="metric-card">
                        <div class="metric-label">Produced Count</div>
                        <div class="metric-value">${produced}</div>
                        ${shift && unit ? `<div class="metric-unit">${unit}</div>` : ''}
                    </div>
                    <div class="metric-card">
                        <div class="metric-label">Target Count</div>
                        <div class="metric-value">${target}</div>
                        ${data.target_count == null ? '<div class="metric-unit">no target recorded</div>' : ''}
                    </div>
                    <div class="metric-card">
                        <div class="metric-label">Uptime</div>
                        <div class="metric-value">${uptime}</div>
                    </div>
                </div>

                <h3 style="margin-top: var(--spacing-xl);">Downtime Analysis</h3>
                <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--spacing-lg); margin-top: var(--spacing-lg);">
                    <div class="metric-card">
                        <div class="metric-label">Total Downtime</div>
                        <div class="metric-value">${downtime}</div>
                        <div class="metric-unit">minutes</div>
                    </div>
                    <div class="metric-card">
                        <div class="metric-label">Stoppage Count</div>
                        <div class="metric-value">${data.stoppage_count || 0}</div>
                        <div class="metric-unit">incidents</div>
                    </div>
                </div>

                ${data.handover_notes ? `
                    <div style="margin-top: var(--spacing-xl); padding: var(--spacing-lg); background-color: rgba(33, 150, 243, 0.1); border-left: 4px solid var(--color-primary); border-radius: var(--border-radius);">
                        <div style="font-weight: 600; margin-bottom: 8px;">Handover Notes</div>
                        <div style="color: var(--color-text-secondary); white-space: pre-wrap;">${data.handover_notes}</div>
                    </div>
                ` : ''}

                <h3 style="margin-top: var(--spacing-xl);">Recorded Stoppages</h3>
                <table style="margin-top: var(--spacing-lg);">
                    <thead>
                        <tr>
                            <th>Start Time</th>
                            <th>End Time</th>
                            <th>Duration</th>
                            <th>Fault Code</th>
                            <th>Description</th>
                            <th>Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${data.stoppages && data.stoppages.length > 0 ? 
                            data.stoppages.map(s => `
                                <tr>
                                    <td>${API.fmtTime(s.start_time)}</td>
                                    <td>${s.end_time ? API.fmtTime(s.end_time) : '—'}</td>
                                    <td>${s.duration_minutes} min</td>
                                    <td>${s.fault_code || '—'}</td>
                                    <td>${s.fault_description || 'Unknown'}</td>
                                    <td><span class="status-badge ${s.status.toLowerCase()}">${s.status}</span></td>
                                </tr>
                            `).join('') 
                            : '<tr><td colspan="6" style="text-align: center; color: var(--color-text-secondary);">No stoppages</td></tr>'
                        }
                    </tbody>
                </table>
            </div>
        `;

        container.innerHTML = html;
    }
}

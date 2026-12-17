// ============================================================
// Analytics.js — MTBF, OEE, and Trend Analysis
// ============================================================

class Analytics {
    static render(data, machineId) {
        const container = document.getElementById('analyticsContent');
        container.innerHTML = '';

        // null means the figure has no data source yet; show "—", not 0%.
        const pct = (v) => v == null ? '—' : `${Math.round(v)}%`;
        const oee = data.oee_percent;
        const mtbf = data.mtbf_hours == null ? '—' : data.mtbf_hours.toFixed(1);
        const trend = data.mtbf_trend || '';
        const notes = data.notes || [];
        // A target only means something next to a measured figure.
        const target = (v, t) => v == null ? '' : `Target: ${t}%`;
        const hasMTBFData = (data.running_hours || 0) > 0 || (data.stops || 0) > 0;
        const liveFrom = data.live_from ? new Date(data.live_from) : null;

        const html = `
            <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--spacing-lg);">
                <!-- OEE Scorecard -->
                <div style="grid-column: 1 / -1;">
                    <div class="metric-card">
                        <div style="display: flex; align-items: center; justify-content: space-between;">
                            <div>
                                <div class="metric-label">Overall Equipment Effectiveness (OEE)</div>
                                <div class="metric-value" style="margin-top: 12px;">${pct(oee)}</div>
                            </div>
                            <div style="text-align: right;">
                                <div style="font-size: 14px; color: var(--color-text-secondary);">${target(oee, 85)}</div>
                                ${oee == null ? '' : `
                                <div style="margin-top: 8px; font-size: 18px; ${oee < 85 ? 'color: var(--color-danger)' : 'color: var(--color-success)'};">
                                    ${oee < 85 ? '↓ Below Target' : '↑ On Target'}
                                </div>`}
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Component Breakdown -->
                <div class="metric-card">
                    <div class="metric-label">Availability</div>
                    <div class="metric-value">${pct(data.availability_percent)}</div>
                    <div class="metric-unit">${target(data.availability_percent, 95)}</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">Performance</div>
                    <div class="metric-value">${pct(data.performance_percent)}</div>
                    <div class="metric-unit">${target(data.performance_percent, 90)}</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">Quality</div>
                    <div class="metric-value">${pct(data.quality_percent)}</div>
                    <div class="metric-unit">${target(data.quality_percent, 98)}</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">MTBF</div>
                    <div class="metric-value">${mtbf}</div>
                    <div class="metric-unit">${hasMTBFData
                        ? `hours (${API.fmtNum(Math.round((data.running_hours || 0) * 10) / 10)} h running, ${data.stops || 0} stops)`
                        : 'hours'}</div>
                    ${trend ? `
                    <div class="metric-trend ${trend.includes('↓') ? 'negative' : 'positive'}">
                        ${trend} vs previous ${data.period_days} days
                    </div>` : ''}
                </div>

                <!-- Period Filter -->
                <div style="grid-column: 1 / -1; padding: var(--spacing-md); background-color: var(--color-bg-light); border-radius: var(--border-radius); color: var(--color-text-secondary); font-size: 12px;">
                    Data period: Last ${data.period_days} days${liveFrom
                        ? `, including the current production day live since ${API.fmtTime(liveFrom)}` : ''}
                    ${notes.length ? `<ul style="margin: 8px 0 0 16px; padding: 0;">${notes.map(n => `<li>${n}</li>`).join('')}</ul>` : ''}
                </div>
            </div>

            ${data.fault_frequency && Object.keys(data.fault_frequency).length > 0 ? `
                <div style="margin-top: var(--spacing-xl);">
                    <h3>Fault Frequency (Last ${data.period_days} Days)</h3>
                    <table style="margin-top: var(--spacing-lg);">
                        <thead>
                            <tr>
                                <th>Fault / Stop</th>
                                <th>Occurrences</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${Object.entries(data.fault_frequency)
                                .sort((a, b) => b[1] - a[1])
                                .slice(0, 10)
                                .map(([code, count]) => `
                                    <tr>
                                        <td>${code || 'Unknown'}</td>
                                        <td>${count}</td>
                                    </tr>
                                `).join('')
                            }
                        </tbody>
                    </table>
                </div>
            ` : ''}
        `;

        container.innerHTML = html;
    }
}

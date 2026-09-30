// ============================================================
// Analytics.js — MTBF, OEE, and Trend Analysis
// ============================================================

class Analytics {
    static render(data, machineId) {
        const container = document.getElementById('analyticsContent');
        container.innerHTML = '';

        const html = `
            <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--spacing-lg);">
                <!-- OEE Scorecard -->
                <div style="grid-column: 1 / -1;">
                    <div class="metric-card">
                        <div style="display: flex; align-items: center; justify-content: space-between;">
                            <div>
                                <div class="metric-label">Overall Equipment Effectiveness (OEE)</div>
                                <div class="metric-value" style="margin-top: 12px;">${Math.round(data.oee_percent || 0)}%</div>
                            </div>
                            <div style="text-align: right;">
                                <div style="font-size: 14px; color: var(--color-text-secondary);">Target: 85%</div>
                                <div style="margin-top: 8px; font-size: 18px; ${(data.oee_percent || 0) < 85 ? 'color: var(--color-danger)' : 'color: var(--color-success)'};">
                                    ${(data.oee_percent || 0) < 85 ? '↓ Below Target' : '↑ On Target'}
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Component Breakdown -->
                <div class="metric-card">
                    <div class="metric-label">Availability</div>
                    <div class="metric-value">${Math.round(data.availability_percent || 0)}%</div>
                    <div class="metric-unit">Target: 95%</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">Performance</div>
                    <div class="metric-value">${Math.round(data.performance_percent || 0)}%</div>
                    <div class="metric-unit">Target: 90%</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">Quality</div>
                    <div class="metric-value">${Math.round(data.quality_percent || 0)}%</div>
                    <div class="metric-unit">Target: 98%</div>
                </div>

                <div class="metric-card">
                    <div class="metric-label">MTBF</div>
                    <div class="metric-value">${Math.round(data.mtbf_hours || 0)}</div>
                    <div class="metric-unit">hours</div>
                    <div class="metric-trend ${data.mtbf_trend && data.mtbf_trend.includes('↓') ? 'negative' : 'positive'}">
                        ${data.mtbf_trend || '→ stable'}
                    </div>
                </div>

                <!-- Period Filter -->
                <div style="grid-column: 1 / -1; padding: var(--spacing-md); background-color: var(--color-bg-light); border-radius: var(--border-radius); color: var(--color-text-secondary); font-size: 12px;">
                    Data period: Last ${data.period_days} days
                </div>
            </div>

            ${data.fault_frequency && Object.keys(data.fault_frequency).length > 0 ? `
                <div style="margin-top: var(--spacing-xl);">
                    <h3>Fault Frequency (Last ${data.period_days} Days)</h3>
                    <table style="margin-top: var(--spacing-lg);">
                        <thead>
                            <tr>
                                <th>Fault Code</th>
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

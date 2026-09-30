// ============================================================
// Maintenance.js — Fault History, Maintenance Logs, Spare Parts
// ============================================================

class Maintenance {
    static currentData = null;
    static currentTab = 'fault-history';

    static render(data, machineId) {
        Maintenance.currentData = data;
        Maintenance.currentTab = 'fault-history';
        
        // Initialize tab buttons
        document.querySelectorAll('.tab-btn').forEach(btn => {
            btn.classList.remove('active');
            if (btn.dataset.tab === 'fault-history') {
                btn.classList.add('active');
            }
        });

        Maintenance.switchTab('fault-history');
    }

    static switchTab(tabName) {
        Maintenance.currentTab = tabName;
        const container = document.getElementById('maintenanceContent');
        container.innerHTML = '';

        switch (tabName) {
            case 'fault-history':
                Maintenance.renderFaultHistory(container);
                break;
            case 'maintenance-logs':
                Maintenance.renderMaintenanceLogs(container);
                break;
            case 'spare-parts':
                Maintenance.renderSpareParts(container);
                break;
            case 'equipment-health':
                Maintenance.renderEquipmentHealth(container);
                break;
        }
    }

    static renderFaultHistory(container) {
        const data = Maintenance.currentData;
        
        if (!data.fault_history || data.fault_history.length === 0) {
            container.innerHTML = '<p style="color: var(--color-text-secondary);">No fault history available</p>';
            return;
        }

        const html = `
            <table style="margin-top: var(--spacing-lg);">
                <thead>
                    <tr>
                        <th>Timestamp</th>
                        <th>Code</th>
                        <th>Description</th>
                        <th>Duration</th>
                        <th>Status</th>
                        <th>Notes</th>
                    </tr>
                </thead>
                <tbody>
                    ${data.fault_history.map(fault => `
                        <tr>
                            <td>${API.fmtDate(fault.timestamp)} ${API.fmtTime(fault.timestamp)}</td>
                            <td><code>${fault.code || '—'}</code></td>
                            <td>${fault.description || 'Unknown'}</td>
                            <td>${fault.duration_minutes} min</td>
                            <td><span class="status-badge ${fault.status.toLowerCase()}">${fault.status}</span></td>
                            <td style="font-size: 12px; color: var(--color-text-secondary);">${fault.notes || '—'}</td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;

        container.innerHTML = html;
    }

    static renderMaintenanceLogs(container) {
        const data = Maintenance.currentData;
        
        if (!data.maintenance_logs || data.maintenance_logs.length === 0) {
            container.innerHTML = '<p style="color: var(--color-text-secondary);">No maintenance logs available</p>';
            return;
        }

        const html = `
            <table style="margin-top: var(--spacing-lg);">
                <thead>
                    <tr>
                        <th>Date</th>
                        <th>Type</th>
                        <th>Technician</th>
                        <th>Summary</th>
                        <th>Details</th>
                    </tr>
                </thead>
                <tbody>
                    ${data.maintenance_logs.map(log => `
                        <tr>
                            <td>${API.fmtDate(log.date)}</td>
                            <td>${log.type}</td>
                            <td>${log.technician}</td>
                            <td>${log.summary}</td>
                            <td style="font-size: 12px; color: var(--color-text-secondary);">${log.details || '—'}</td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;

        container.innerHTML = html;
    }

    static renderSpareParts(container) {
        const data = Maintenance.currentData;
        
        if (!data.spare_parts || data.spare_parts.length === 0) {
            container.innerHTML = '<p style="color: var(--color-text-secondary);">No spare parts inventory</p>';
            return;
        }

        const html = `
            <table style="margin-top: var(--spacing-lg);">
                <thead>
                    <tr>
                        <th>Part Number</th>
                        <th>Description</th>
                        <th>On Hand</th>
                        <th>Reorder Point</th>
                        <th>Supplier</th>
                        <th>Status</th>
                    </tr>
                </thead>
                <tbody>
                    ${data.spare_parts.map(part => `
                        <tr>
                            <td><code>${part.part_number}</code></td>
                            <td>${part.description}</td>
                            <td style="font-weight: 600;">${part.on_hand}</td>
                            <td>${part.reorder_point}</td>
                            <td>${part.supplier}</td>
                            <td>
                                <span class="status-badge" style="background-color: ${
                                    part.status === 'in_stock' ? 'rgba(76, 175, 80, 0.2)' : 
                                    part.status === 'low_stock' ? 'rgba(255, 152, 0, 0.2)' : 
                                    'rgba(244, 67, 54, 0.2)'
                                }; color: ${
                                    part.status === 'in_stock' ? 'var(--color-success)' : 
                                    part.status === 'low_stock' ? 'var(--color-warning)' : 
                                    'var(--color-danger)'
                                };">
                                    ${part.status.replace('_', ' ').toUpperCase()}
                                </span>
                            </td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;

        container.innerHTML = html;
    }

    static renderEquipmentHealth(container) {
        const data = Maintenance.currentData;
        const health = data.equipment_health;

        if (!health) {
            container.innerHTML = '<p style="color: var(--color-text-secondary);">No equipment health data</p>';
            return;
        }

        const html = `
            <div class="metric-card" style="margin-top: var(--spacing-lg);">
                <div style="display: flex; justify-content: space-between; align-items: center;">
                    <div>
                        <div class="metric-label">Overall Health Score</div>
                        <div class="metric-value" style="margin-top: 12px;">${health.overall_score || 0}/100</div>
                    </div>
                    <div style="text-align: right;">
                        <span class="status-badge" style="background-color: ${
                            health.status === 'good' ? 'rgba(76, 175, 80, 0.2)' : 
                            health.status === 'fair' ? 'rgba(255, 152, 0, 0.2)' : 
                            'rgba(244, 67, 54, 0.2)'
                        }; color: ${
                            health.status === 'good' ? 'var(--color-success)' : 
                            health.status === 'fair' ? 'var(--color-warning)' : 
                            'var(--color-danger)'
                        }; font-size: 16px;">
                            ${health.status.toUpperCase()}
                        </span>
                    </div>
                </div>
            </div>

            ${health.components ? `
                <h3 style="margin-top: var(--spacing-xl);">Component Status</h3>
                <div style="display: grid; gap: var(--spacing-md); margin-top: var(--spacing-lg);">
                    ${Object.entries(health.components).map(([name, comp]) => `
                        <div class="metric-card">
                            <div style="display: flex; justify-content: space-between; align-items: center;">
                                <div style="flex: 1;">
                                    <div class="metric-label">${name}</div>
                                    <div style="margin-top: 8px; font-size: 18px; font-weight: 600;">
                                        ${comp.score || 0}/100
                                        <span style="font-size: 12px; color: var(--color-text-secondary);">
                                            ${comp.status}
                                        </span>
                                    </div>
                                    ${comp.notes ? `<div style="margin-top: 8px; font-size: 12px; color: var(--color-text-secondary);">${comp.notes}</div>` : ''}
                                </div>
                            </div>
                        </div>
                    `).join('')}
                </div>
            ` : ''}

            ${health.predictive_alerts && health.predictive_alerts.length > 0 ? `
                <div style="margin-top: var(--spacing-xl); padding: var(--spacing-lg); background-color: rgba(244, 67, 54, 0.1); border-left: 4px solid var(--color-danger); border-radius: var(--border-radius);">
                    <div style="font-weight: 600; margin-bottom: 8px; color: var(--color-danger);">⚠️ Predictive Alerts</div>
                    <ul style="margin-left: 20px; color: var(--color-text-secondary);">
                        ${health.predictive_alerts.map(alert => `<li>${alert}</li>`).join('')}
                    </ul>
                </div>
            ` : ''}
        `;

        container.innerHTML = html;
    }
}

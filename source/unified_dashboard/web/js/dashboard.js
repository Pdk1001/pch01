// ============================================================
// Dashboard.js — Real-Time Metrics Display
// ============================================================

class Dashboard {
    static render(data, machineId) {
        Dashboard.renderMetrics(data);
        Dashboard.renderStoppages(data);
        
        // Auto-refresh every 5 seconds
        if (Dashboard.refreshInterval) clearInterval(Dashboard.refreshInterval);
        Dashboard.refreshInterval = setInterval(() => {
            shell.loadSubItemContent(machineId, 'dashboard', false);
        }, 5000);
    }

    static renderMetrics(data) {
        const container = document.getElementById('dashboardMetrics');
        container.innerHTML = '';

        // Status card
        const statusCard = document.createElement('div');
        statusCard.className = 'metric-card';
        statusCard.innerHTML = `
            <div class="metric-label">Machine Status</div>
            <div style="display: flex; align-items: center; gap: 12px; margin-top: 12px;">
                <span class="status-badge ${data.status.toLowerCase()}">${data.status}</span>
            </div>
        `;
        container.appendChild(statusCard);

        // Product (HMPS): product type and carton format from controller tags.
        if (data.product_type || data.carton_format) {
            const productCard = document.createElement('div');
            productCard.className = 'metric-card';
            productCard.innerHTML = `
                <div class="metric-label">Product</div>
                <div class="metric-value" style="font-size: 24px;"></div>
                <div class="metric-unit"></div>
            `;
            // textContent: names come from config and are not HTML.
            productCard.querySelector('.metric-value').textContent = data.product_type || '—';
            productCard.querySelector('.metric-unit').textContent =
                data.carton_format ? `carton ${data.carton_format}` : 'carton —';
            container.appendChild(productCard);
        }

        // OFFLINE: no live controller data, so there is no current rate.
        const offline = data.status === 'OFFLINE';
        // The backend sends a zero time when no live message has arrived yet.
        const hasUpdate = data.last_updated && new Date(data.last_updated).getFullYear() > 2000;

        // Rate card
        if (data.rate !== undefined) {
            const rateCard = document.createElement('div');
            rateCard.className = 'metric-card';
            rateCard.innerHTML = `
                <div class="metric-label">Production Rate</div>
                <div class="metric-value">${offline ? '—' : Number(data.rate).toLocaleString('en-ZA', { minimumFractionDigits: 1, maximumFractionDigits: 1 })}</div>
                <div class="metric-unit">${data.rate_unit || 'cans/min'}</div>
            `;
            container.appendChild(rateCard);
        }

        // No real shift figures (no shift row, no PLC shift tags): show "—"
        // rather than zeros or the lifetime counter.
        const noShift = data.shift_data_available === false;

        // Produced this shift
        if (data.produced_shift !== undefined) {
            const producedCard = document.createElement('div');
            producedCard.className = 'metric-card';
            producedCard.innerHTML = `
                <div class="metric-label">Produced This Shift</div>
                <div class="metric-value">${noShift ? '—' : API.fmtNum(data.produced_shift)}</div>
                <div class="metric-unit">${data.count_unit || 'cans'}</div>
            `;
            container.appendChild(producedCard);
        }

        // Total counter
        if (data.total_counter_available === true && data.total_counter !== undefined) {
            const totalCard = document.createElement('div');
            totalCard.className = 'metric-card';
            totalCard.innerHTML = `
                <div class="metric-label">Total Counter</div>
                <div class="metric-value">${API.fmtNum(data.total_counter)}</div>
                <div class="metric-unit">all-time</div>
            `;
            container.appendChild(totalCard);
        }

        // Last updated
        const updateCard = document.createElement('div');
        updateCard.className = 'metric-card';
        updateCard.innerHTML = `
            <div class="metric-label">Last Updated</div>
            <div style="font-family: 'Monaco', monospace; font-size: 14px; margin-top: 12px;">
                ${hasUpdate ? `${API.fmtDate(data.last_updated)} ${API.fmtTime(data.last_updated)}` : '—'}
            </div>
        `;
        container.appendChild(updateCard);

        // Runtime
        if (data.runtime_minutes !== undefined) {
            const runtimeCard = document.createElement('div');
            runtimeCard.className = 'metric-card';
            const hours = Math.floor(data.runtime_minutes / 60);
            const minutes = data.runtime_minutes % 60;
            runtimeCard.innerHTML = `
                <div class="metric-label">Shift Runtime</div>
                <div class="metric-value">${noShift ? '—' : `${String(hours).padStart(2, '0')}:${String(minutes).padStart(2, '0')}`}</div>
                <div class="metric-unit">HH:MM</div>
            `;
            container.appendChild(runtimeCard);
        }

        // Downtime
        if (data.downtime_minutes !== undefined) {
            const downtimeCard = document.createElement('div');
            downtimeCard.className = 'metric-card';
            const hours = Math.floor(data.downtime_minutes / 60);
            const minutes = data.downtime_minutes % 60;
            downtimeCard.innerHTML = `
                <div class="metric-label">Total Downtime</div>
                <div class="metric-value" style="color: #FF9800;">${noShift ? '—' : `${String(hours).padStart(2, '0')}:${String(minutes).padStart(2, '0')}`}</div>
                <div class="metric-unit">HH:MM</div>
            `;
            container.appendChild(downtimeCard);
        }

        // Efficiency
        if (data.efficiency_percent !== undefined) {
            const efficiencyCard = document.createElement('div');
            efficiencyCard.className = 'metric-card';
            const effColor = noShift ? 'inherit' : data.efficiency_percent >= 90 ? '#4CAF50' : data.efficiency_percent >= 75 ? '#FF9800' : '#F44336';
            efficiencyCard.innerHTML = `
                <div class="metric-label">Overall Efficiency</div>
                <div class="metric-value" style="color: ${effColor};">${noShift ? '—' : data.efficiency_percent.toFixed(1)}</div>
                <div class="metric-unit">%</div>
            `;
            container.appendChild(efficiencyCard);
        }
    }

    static renderStoppages(data) {
        const tbody = document.getElementById('stoppagesBody');
        if (!tbody) return;

        tbody.innerHTML = '';

        if (!data.stoppages || data.stoppages.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" style="text-align: center; color: var(--color-text-secondary);">No stoppages recorded</td></tr>';
            return;
        }

        for (const stoppage of data.stoppages) {
            const tr = document.createElement('tr');
            
            const statusClass = stoppage.status === 'active' ? 'stop-active' : 'stop-resolved';
            const endTime = stoppage.end_time ? `${API.fmtTime(stoppage.end_time)}` : '—';
            
            tr.innerHTML = `
                <td>${API.fmtTime(stoppage.start_time)}</td>
                <td>${stoppage.fault_code || '—'}</td>
                <td>${stoppage.fault_description || 'Unknown'}</td>
                <td>${stoppage.duration_minutes} min</td>
                <td><span class="status-badge ${stoppage.status.toLowerCase()}">${stoppage.status}</span></td>
            `;
            
            tbody.appendChild(tr);
        }
    }

    static stopRefresh() {
        if (Dashboard.refreshInterval) {
            clearInterval(Dashboard.refreshInterval);
            Dashboard.refreshInterval = null;
        }
    }
}

Dashboard.refreshInterval = null;

/* page-utilities.js — Water Utilities Dashboard Page Module
   Displays daily/weekly/monthly water consumption with trend charts.
   Integrated into plant_dashboard unified monitoring interface.        */

Shell.register('utilities', (() => {

  let timers = [];
  let charts = {};

  // ── Skeleton ──────────────────────────────────────────────────────────────

  function renderSkeleton(container) {
    container.innerHTML = `
      <div class="page-header">
        <span class="page-header-title">Water Utilities</span>
        <span class="page-header-sub" id="util-updated">—</span>
      </div>

      <!-- KPI Cards -->
      <div class="kpi-grid" id="kpi-grid">
        <div class="kpi-card">
          <div class="kpi-label">Today's Consumption</div>
          <div class="kpi-value" id="kpi-daily">—</div>
          <div class="kpi-sub" id="kpi-daily-sub">liters</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-label">This Week</div>
          <div class="kpi-value" id="kpi-weekly">—</div>
          <div class="kpi-sub" id="kpi-weekly-sub">liters</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-label">This Month</div>
          <div class="kpi-value" id="kpi-monthly">—</div>
          <div class="kpi-sub" id="kpi-monthly-sub">liters</div>
        </div>
        <div class="kpi-card">
          <div class="kpi-label">Current Flow Rate</div>
          <div class="kpi-value" id="kpi-rate">—</div>
          <div class="kpi-sub" id="kpi-rate-sub">liters/hour</div>
        </div>
      </div>

      <!-- Tabs -->
      <div class="chart-tabs" id="chart-tabs">
        <button class="tab-button active" data-tab="24h">24-Hour Trend</button>
        <button class="tab-button" data-tab="daily">Daily (30 days)</button>
        <button class="tab-button" data-tab="weekly">Weekly (13 weeks)</button>
      </div>

      <!-- 24-Hour Trend Chart -->
      <div class="tab-content active" id="tab-24h">
        <div class="chart-container">
          <div id="chart-24h" style="width:100%;height:300px"></div>
        </div>
      </div>

      <!-- Daily Chart -->
      <div class="tab-content" id="tab-daily">
        <div class="chart-container">
          <div id="chart-daily" style="width:100%;height:400px"></div>
        </div>
        <div class="chart-stats" id="daily-stats">
          <div>Total: <span id="daily-total">—</span> L</div>
          <div>Average: <span id="daily-avg">—</span> L/day</div>
        </div>
      </div>

      <!-- Weekly Chart -->
      <div class="tab-content" id="tab-weekly">
        <div class="chart-container">
          <div id="chart-weekly" style="width:100%;height:400px"></div>
        </div>
        <div class="chart-stats" id="weekly-stats">
          <div>Total: <span id="weekly-total">—</span> L</div>
          <div>Average: <span id="weekly-avg">—</span> L/week</div>
        </div>
      </div>

      <!-- Data Table -->
      <div class="data-section">
        <h3>Recent Daily Data</h3>
        <table class="data-table">
          <thead>
            <tr>
              <th>Date</th>
              <th>Consumption (L)</th>
              <th>vs Yesterday</th>
              <th>Notes</th>
            </tr>
          </thead>
          <tbody id="data-tbody">
            <tr><td colspan="4" style="text-align:center;color:var(--muted)">Loading…</td></tr>
          </tbody>
        </table>
      </div>

      <div class="status-footer">
        <span id="status-badge" class="state-badge healthy">HEALTHY</span>
        <span id="last-sync">Last sync: —</span>
      </div>
    `;

    // Wire tab buttons
    container.querySelectorAll('.tab-button').forEach(btn => {
      btn.addEventListener('click', () => {
        container.querySelectorAll('.tab-button').forEach(b => b.classList.remove('active'));
        container.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));
        btn.classList.add('active');
        const tabId = 'tab-' + btn.dataset.tab;
        document.getElementById(tabId).classList.add('active');
      });
    });
  }

  // ── Data Fetching ─────────────────────────────────────────────────────────

  async function fetchCurrent() {
    try {
      return await Shell.api('water/api/water/current');
    } catch (err) {
      console.error('ERROR fetching current water state:', err);
      return null;
    }
  }

  async function fetchDaily() {
    try {
      return await Shell.api('water/api/water/daily');
    } catch (err) {
      console.error('ERROR fetching daily consumption:', err);
      return { period: '30_days', data: [], total_liters: 0, average_daily: 0 };
    }
  }

  async function fetchWeekly() {
    try {
      return await Shell.api('water/api/water/weekly');
    } catch (err) {
      console.error('ERROR fetching weekly consumption:', err);
      return { period: '13_weeks', data: [], total_liters: 0, average_weekly: 0 };
    }
  }

  async function fetchHourly(hours = 24) {
    try {
      return await Shell.api(`water/api/water/hourly?hours=${hours}`);
    } catch (err) {
      console.error('ERROR fetching hourly consumption:', err);
      return { period_hours: hours, data: [] };
    }
  }

  // ── Updates ───────────────────────────────────────────────────────────────

  async function updateKPIs() {
    const current = await fetchCurrent();
    if (!current) return;

    Shell.setDot('utilities', 'HEALTHY');

    document.getElementById('kpi-daily').textContent = Shell.fmt.num(current.daily_liters);
    document.getElementById('kpi-weekly').textContent = Shell.fmt.num(current.weekly_liters);
    document.getElementById('kpi-monthly').textContent = Shell.fmt.num(current.monthly_liters);
    document.getElementById('kpi-rate').textContent = current.current_rate_lph.toFixed(1);

    // Status badge
    const badge = document.getElementById('status-badge');
    badge.textContent = current.status.toUpperCase();
    badge.className = 'state-badge ' + (current.status === 'healthy' ? 'healthy' : 'warning');

    document.getElementById('last-sync').textContent = 'Last sync: ' + Shell.fmt.time(current.timestamp);
  }

  async function updateCharts() {
    // 24-Hour Trend
    const hourly = await fetchHourly(24);
    render24hChart(hourly);

    // Daily (30 days)
    const daily = await fetchDaily();
    renderDailyChart(daily);

    // Weekly (13 weeks)
    const weekly = await fetchWeekly();
    renderWeeklyChart(weekly);
  }

  // ── Chart Rendering ──────────────────────────────────────────────────────

  function render24hChart(data) {
    if (!data.data || data.data.length === 0) return;

    const series = [{
      name: 'Flow Rate (L/h)',
      data: data.data.map(d => parseFloat(d.flow_rate_lph))
    }];

    const categories = data.data.map(d => {
      const ts = new Date(d.timestamp);
      return ts.getHours() + ':00';
    });

    const options = {
      chart: { type: 'line', height: 300, toolbar: { show: false } },
      series: series,
      xaxis: { categories: categories },
      yaxis: { title: { text: 'L/h' } },
      stroke: { curve: 'smooth' },
      colors: ['#06b6d4'],
      theme: { mode: 'dark' }
    };

    if (charts.chart24h) charts.chart24h.destroy();
    charts.chart24h = new ApexCharts(document.getElementById('chart-24h'), options);
    charts.chart24h.render();
  }

  function renderDailyChart(data) {
    if (!data.data || data.data.length === 0) return;

    // Reverse to show chronological order (oldest first)
    const reversed = [...data.data].reverse();

    const series = [{
      name: 'Consumption (L)',
      data: reversed.map(d => parseFloat(d.liters))
    }];

    const categories = reversed.map(d => d.date);

    const options = {
      chart: { type: 'bar', height: 400, toolbar: { show: false } },
      series: series,
      xaxis: { categories: categories },
      yaxis: { title: { text: 'Liters' } },
      colors: ['#06b6d4'],
      theme: { mode: 'dark' }
    };

    if (charts.chartDaily) charts.chartDaily.destroy();
    charts.chartDaily = new ApexCharts(document.getElementById('chart-daily'), options);
    charts.chartDaily.render();

    // Update stats
    document.getElementById('daily-total').textContent = data.total_liters.toFixed(0);
    document.getElementById('daily-avg').textContent = data.average_daily.toFixed(1);
  }

  function renderWeeklyChart(data) {
    if (!data.data || data.data.length === 0) return;

    // Reverse to show chronological order
    const reversed = [...data.data].reverse();

    const series = [{
      name: 'Consumption (L)',
      data: reversed.map(d => parseFloat(d.liters))
    }];

    const categories = reversed.map(d => d.week);

    const options = {
      chart: { type: 'bar', height: 400, toolbar: { show: false } },
      series: series,
      xaxis: { categories: categories },
      yaxis: { title: { text: 'Liters' } },
      colors: ['#06b6d4'],
      theme: { mode: 'dark' }
    };

    if (charts.chartWeekly) charts.chartWeekly.destroy();
    charts.chartWeekly = new ApexCharts(document.getElementById('chart-weekly'), options);
    charts.chartWeekly.render();

    // Update stats
    document.getElementById('weekly-total').textContent = data.total_liters.toFixed(0);
    document.getElementById('weekly-avg').textContent = data.average_weekly.toFixed(1);
  }

  // ── Data Table ────────────────────────────────────────────────────────────

  async function updateDataTable() {
    const daily = await fetchDaily();
    if (!daily.data || daily.data.length === 0) {
      document.getElementById('data-tbody').innerHTML =
        '<tr><td colspan="4" style="text-align:center;color:var(--muted)">No data available</td></tr>';
      return;
    }

    let rows = '';
    for (let i = 0; i < daily.data.length; i++) {
      const d = daily.data[i];
      const prev = i + 1 < daily.data.length ? daily.data[i + 1] : null;
      const diff = prev ? ((d.liters - prev.liters) / prev.liters * 100) : 0;
      const diffStr = diff > 0 ? `+${diff.toFixed(1)}%` : `${diff.toFixed(1)}%`;
      const diffClass = diff > 0 ? 'diff-up' : (diff < 0 ? 'diff-down' : 'diff-neutral');

      rows += `
        <tr>
          <td>${d.date}</td>
          <td>${d.liters.toFixed(1)}</td>
          <td class="${diffClass}">${prev ? diffStr : '—'}</td>
          <td>${d.notes || '—'}</td>
        </tr>
      `;
    }

    document.getElementById('data-tbody').innerHTML = rows;
  }

  // ── Module Interface ──────────────────────────────────────────────────────

  function init(container) {
    renderSkeleton(container);
    refreshAll();

    // Refresh every 10 seconds (matches service polling interval)
    const id = setInterval(refreshAll, 10000);
    timers.push(id);
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
    Object.values(charts).forEach(c => c && c.destroy());
    charts = {};
  }

  async function refreshAll() {
    await updateKPIs();
    await updateCharts();
    await updateDataTable();

    const el = document.getElementById('util-updated');
    if (el) el.textContent = 'Updated ' + Shell.fmt.time(new Date().toISOString());
  }

  return { init, destroy };

})());

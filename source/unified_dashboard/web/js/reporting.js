// ============================================================
// Reporting.js — Shift Summaries & Reports
// ============================================================

class Reporting {
    // null shows the shift running now; { date, shift } shows a chosen one.
    static selection = null;
    // The report on screen, which the exports use.
    static data = null;

    static endpoint(machineId) {
        const base = `/api/machines/${encodeURIComponent(machineId)}/reporting`;
        if (!this.selection) return base;
        const query = new URLSearchParams({ date: this.selection.date, shift: this.selection.shift });
        return `${base}?${query}`;
    }

    // reload loads the report again for the current selection.
    static setupControls(reload) {
        const date = document.getElementById('reportDate');
        const shift = document.getElementById('reportShift');
        if (!date || !shift) return;

        const choose = () => {
            if (!date.value) {
                this.syncControls();
                return;
            }
            if (this.shiftStart(date.value, shift.value) > new Date()) {
                this.showMessage(`The ${this.shiftName(shift.value).toLowerCase()} shift of ${date.value} has not started yet.`);
                this.syncControls();
                return;
            }
            this.selection = { date: date.value, shift: shift.value };
            reload();
        };
        date.addEventListener('change', choose);
        shift.addEventListener('change', choose);
        document.getElementById('reportCurrent')?.addEventListener('click', () => {
            this.selection = null;
            reload();
        });
        document.getElementById('exportCSV')?.addEventListener('click', () => this.exportCSV());
        document.getElementById('exportPDF')?.addEventListener('click', () => this.exportPDF());
        // Ctrl+P prints the same layout; keep its print time right too.
        window.addEventListener('beforeprint', () => this.stampPrintTime());
    }

    // syncControls shows the shift on screen in the picker, also after a
    // refused choice.
    static syncControls() {
        const date = document.getElementById('reportDate');
        const shift = document.getElementById('reportShift');
        const current = document.getElementById('reportCurrent');
        if (!date || !shift) return;
        date.max = this.localDate(new Date());
        if (this.data) {
            date.value = this.data.shift_date;
            shift.value = this.data.shift_type;
        }
        if (current) current.disabled = !!(this.data && this.data.current_shift);
    }

    static showMessage(text) {
        const message = document.getElementById('reportMessage');
        if (message) message.textContent = text || '';
    }

    static render(data, machineId) {
        this.data = data;
        this.syncControls();
        this.showMessage('');

        const container = document.getElementById('reportContent');
        container.innerHTML = '';
        const esc = this.esc;

        // "—" where the shift has no real source, rather than a zero that
        // reads like a measurement.
        const shift = data.shift_data_available;
        const dash = '—';
        const produced = shift ? API.fmtNum(data.produced_count || 0) : dash;
        const target = data.target_count == null ? dash : API.fmtNum(data.target_count);
        const uptime = shift ? `${Math.round(data.uptime_percent || 0)}%` : dash;
        const downtime = shift ? (data.downtime_minutes || 0) : dash;
        const unit = data.count_unit || '';
        const shiftName = this.shiftName(data.shift_type);
        const state = data.current_shift ? 'In progress: figures so far' : 'Ended';
        const source = shift
            ? `Figures from: ${esc(data.data_source || 'recorded shift data')}`
            : 'No shift figures recorded for this shift.';

        const html = `
            <div class="report-sheet" style="background-color: var(--color-bg-light); padding: var(--spacing-lg); border-radius: var(--border-radius-lg);">
                <div class="report-headline">
                    <h3>${esc(data.machine_name)} · ${shiftName} shift · ${API.fmtDate(data.shift_start)}</h3>
                    <div class="report-subline">${esc(state)} · ${source}</div>
                    <div class="report-subline print-only" id="reportPrinted"></div>
                </div>

                <h3 style="margin-top: var(--spacing-xl);">Shift Information</h3>
                <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--spacing-lg); margin-top: var(--spacing-lg);">
                    <div>
                        <div class="metric-label">Shift Type</div>
                        <div style="font-size: 18px; margin-top: 8px;">${esc(data.shift_type || 'DAY')}</div>
                    </div>
                    <div>
                        <div class="metric-label">Shift Start</div>
                        <div style="font-size: 14px; margin-top: 8px; font-family: monospace;">
                            ${API.fmtDate(data.shift_start)} ${API.fmtTime(data.shift_start)}
                        </div>
                    </div>
                    <div>
                        <div class="metric-label">Shift End</div>
                        <div style="font-size: 14px; margin-top: 8px; font-family: monospace;">
                            ${API.fmtDate(data.shift_end)} ${API.fmtTime(data.shift_end)}${data.current_shift ? ' (in progress)' : ''}
                        </div>
                    </div>
                </div>

                <h3 style="margin-top: var(--spacing-xl);">Production Metrics</h3>
                <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--spacing-lg); margin-top: var(--spacing-lg);">
                    <div class="metric-card">
                        <div class="metric-label">Produced Count</div>
                        <div class="metric-value">${produced}</div>
                        ${shift && unit ? `<div class="metric-unit">${esc(unit)}</div>` : ''}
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
                        <div style="color: var(--color-text-secondary); white-space: pre-wrap;">${esc(data.handover_notes)}</div>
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
                                    <td>${this.stopTime(s.start_time, data.shift_start)}</td>
                                    <td>${this.hasTime(s.end_time) ? this.stopTime(s.end_time, data.shift_start) : '—'}</td>
                                    <td>${s.duration_minutes} min</td>
                                    <td>${esc(s.fault_code || '—')}</td>
                                    <td>${esc(s.fault_description || 'Unknown')}</td>
                                    <td><span class="status-badge ${esc((s.status || '').toLowerCase())}">${esc(s.status)}</span></td>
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

    // ---------- Exports ----------

    static exportCSV() {
        const d = this.data;
        if (!d) {
            this.showMessage('Load a report before exporting it.');
            return;
        }
        const has = d.shift_data_available;
        const rows = [
            ['Machine', d.machine_name],
            ['Shift', d.shift_type],
            ['Shift date', d.shift_date],
            ['Shift start', this.stamp(d.shift_start)],
            ['Shift end', this.stamp(d.shift_end)],
            ['Status', d.current_shift ? 'In progress (figures so far)' : 'Ended'],
            ['Figures from', has ? (d.data_source || '') : 'No shift figures recorded'],
            ['Produced', has ? d.produced_count : '', d.count_unit || ''],
            ['Target', d.target_count == null ? '' : d.target_count],
            ['Uptime %', has ? Math.round((d.uptime_percent || 0) * 10) / 10 : ''],
            ['Downtime (min)', has ? d.downtime_minutes : ''],
            ['Stoppage count', d.stoppage_count || 0],
            ['Exported', this.stamp(new Date())],
            [],
            ['Start', 'End', 'Duration (min)', 'Fault code', 'Description', 'Status'],
            ...(d.stoppages || []).map(s => [
                this.stamp(s.start_time),
                this.hasTime(s.end_time) ? this.stamp(s.end_time) : '',
                s.duration_minutes,
                s.fault_code || '',
                s.fault_description || '',
                s.status || '',
            ]),
        ];
        // The byte-order mark makes Excel read the file as UTF-8 (Pâté, °C).
        const text = '﻿' + rows.map(row => row.map(cell => this.csvCell(cell)).join(',')).join('\r\n') + '\r\n';
        const url = URL.createObjectURL(new Blob([text], { type: 'text/csv;charset=utf-8' }));
        const link = document.createElement('a');
        link.href = url;
        link.download = `${this.fileBase()}.csv`;
        document.body.appendChild(link);
        link.click();
        link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
    }

    // The browser's print dialog saves the report as a PDF ("Save as PDF").
    // The print stylesheet leaves out everything but the report.
    static exportPDF() {
        if (!this.data) {
            this.showMessage('Load a report before exporting it.');
            return;
        }
        // The page title is the PDF's suggested file name.
        const title = document.title;
        const restore = () => {
            document.title = title;
            window.removeEventListener('afterprint', restore);
        };
        window.addEventListener('afterprint', restore);
        document.title = this.fileBase();
        window.print();
    }

    static stampPrintTime() {
        const printed = document.getElementById('reportPrinted');
        if (printed) printed.textContent = `Printed ${this.stamp(new Date())}`;
    }

    static csvCell(value) {
        if (value === null || value === undefined) return '';
        if (typeof value === 'number') return String(value);
        let text = String(value);
        // A leading = + - @ would run as a formula in a spreadsheet.
        if (/^[=+\-@\t\r]/.test(text)) text = `'${text}`;
        return /[",\r\n]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
    }

    static fileBase() {
        const d = this.data;
        return `${d.machine_id}_${d.shift_date}_${(d.shift_type || '').toLowerCase()}-shift`.replace(/[^A-Za-z0-9_.-]/g, '_');
    }

    // ---------- Formatting ----------

    static shiftName(type) {
        return type === 'NIGHT' ? 'Night' : 'Day';
    }

    // Shift start in the browser's time zone, which is the plant's.
    static shiftStart(date, type) {
        return new Date(`${date}T${type === 'NIGHT' ? '19' : '07'}:00:00`);
    }

    static localDate(when) {
        const pad = n => String(n).padStart(2, '0');
        return `${when.getFullYear()}-${pad(when.getMonth() + 1)}-${pad(when.getDate())}`;
    }

    // stamp is YYYY-MM-DD HH:MM in local time.
    static stamp(when) {
        const t = when instanceof Date ? when : new Date(when);
        const pad = n => String(n).padStart(2, '0');
        return `${this.localDate(t)} ${pad(t.getHours())}:${pad(t.getMinutes())}`;
    }

    // Go sends a missing end time as the zero time.
    static hasTime(iso) {
        return !!iso && !iso.startsWith('0001-');
    }

    // Time of a stop, with its date when that differs from the shift start's.
    static stopTime(iso, shiftStart) {
        const sameDay = this.localDate(new Date(iso)) === this.localDate(new Date(shiftStart));
        return sameDay ? API.fmtTime(iso) : `${API.fmtDate(iso)} ${API.fmtTime(iso)}`;
    }

    static esc(value) {
        return String(value ?? '').replace(/[&<>"']/g, c => (
            { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
    }
}

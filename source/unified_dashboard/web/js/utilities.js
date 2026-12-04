// Water page. Monitor shows mixing-tank totals. Technical keeps the raw tags.

const UtilitiesPage = {
    timer: null,
    tab: 'monitor',

    start() {
        this.stop();
        this.refresh();
        this.timer = setInterval(() => this.refresh(), 5000);
    },

    stop() {
        if (this.timer) {
            clearInterval(this.timer);
            this.timer = null;
        }
    },

    show(pageId) {
        this.tab = pageId || 'monitor';
        document.querySelectorAll('[id^="water-panel-"]').forEach(panel => {
            panel.style.display = panel.id === `water-panel-${this.tab}` ? 'block' : 'none';
        });
    },

    async refresh() {
        const view = document.getElementById('view-utilities');
        if (!view || view.style.display === 'none') {
            return;
        }
        try {
            const data = await API.fetch('/api/utilities/water');
            this.render(data);
        } catch (error) {
            document.getElementById('waterMeta').textContent = 'Could not load water readings.';
        }
    },

    render(data) {
        const when = data.read_at ? new Date(data.read_at).toLocaleTimeString('en-ZA') : 'unknown';
        const lines = data.lines || [];
        const live = lines.filter(line => line.connected).length;
        document.getElementById('waterMeta').textContent =
            `${live} of ${lines.length || 2} lines live · updated ${when}`;
        this.renderLines(lines);
        this.renderTechnical(data);
    },

    renderLines(lines) {
        const root = document.getElementById('waterLines');
        root.replaceChildren();
        if (!lines.length) {
            const empty = document.createElement('p');
            empty.className = 'water-line-note';
            empty.textContent = 'No mixing-tank readings yet.';
            root.appendChild(empty);
            return;
        }
        for (const line of lines) {
            root.appendChild(this.linePanel(line));
        }
    },

    linePanel(line) {
        const panel = document.createElement('section');
        panel.className = 'water-line';

        const head = document.createElement('div');
        head.className = 'water-line-head';
        const title = document.createElement('h3');
        title.textContent = line.connected ? line.line : `${line.line} · not connected`;
        const total = document.createElement('div');
        total.className = 'water-line-total';
        total.textContent = line.connected ? this.grouped(line.total_counts) : '—';
        head.appendChild(title);
        head.appendChild(total);
        panel.appendChild(head);

        const note = document.createElement('p');
        note.className = 'water-line-note';
        const bits = [`${line.plc_ip || ''}`, `usage ${this.grouped(line.usage)}`];
        if (line.has_pump) bits.push(line.pump_on ? 'pump running' : 'pump stopped');
        if (line.line === 'Main Line') bits.push(line.pulse_on ? 'shared pulse held on' : 'shared pulse off');
        note.textContent = bits.filter(Boolean).join(' · ');
        panel.appendChild(note);

        if (line.error && !line.connected) {
            const alert = document.createElement('p');
            alert.className = 'water-alert';
            alert.textContent = line.error;
            panel.appendChild(alert);
        }

        const table = document.createElement('table');
        table.className = 'water-table';
        const headRow = document.createElement('tr');
        for (const label of ['Mixer', 'Valve', 'This dose', 'Quantity', 'Status']) {
            const cell = document.createElement('th');
            cell.textContent = label;
            headRow.appendChild(cell);
        }
        const thead = document.createElement('thead');
        thead.appendChild(headRow);
        table.appendChild(thead);

        const body = document.createElement('tbody');
        for (const mixer of line.mixers || []) {
            const row = document.createElement('tr');
            if ((line.line === 'KS Line' && mixer.pulse_on) || (line.line === 'Main Line' && line.pulse_on)) {
                row.className = 'water-row-alert';
            }
            const dose = `${this.grouped(mixer.acc)} / ${this.grouped(mixer.pre)}`;
            const qty = mixer.has_qty
                ? `${this.num(mixer.actual, 3)} / ${this.num(mixer.target, 3)}`
                : `last ${this.num(mixer.actual, 3)}`;
            for (const text of [mixer.name, mixer.valve, dose, qty, this.mixerStatus(line, mixer)]) {
                const cell = document.createElement('td');
                cell.textContent = text;
                row.appendChild(cell);
            }
            body.appendChild(row);
        }
        table.appendChild(body);
        panel.appendChild(table);
        return panel;
    },

    mixerStatus(line, mixer) {
        const bits = [];
        if (mixer.has_valve_open) bits.push(mixer.valve_open ? 'Valve open' : 'Valve closed');
        if (line.line === 'KS Line') bits.push(mixer.pulse_on ? 'Pulse held' : 'Pulse off');
        if (line.line === 'Main Line') bits.push(mixer.acc > 0 ? 'Filling' : 'Idle');
        return bits.join(' · ') || '—';
    },

    renderTechnical(data) {
        const meter = document.getElementById('waterMeterBody');
        meter.replaceChildren();
        const rows = [
            ['Controller clock', data.clock || '—'],
            ['Pulse input', data.pulse_on ? 'ON' : 'OFF'],
            ['Raw pulses', this.grouped(data.raw_pulses)],
            ['Today', this.literRow(data.daily, 'liters', 'pulses')],
            ['This week', this.literRow(data.weekly, 'liters', 'pulses')],
            ['This month', this.literRow(data.monthly, 'liters', 'pulses')],
            ['Yesterday', this.literRow(data.daily, 'last_liters', 'last_pulses')],
            ['Last week', this.literRow(data.weekly, 'last_liters', 'last_pulses')],
            ['Last month', this.literRow(data.monthly, 'last_liters', 'last_pulses')],
            ['Rate', `${this.num(data.rate_lph, 3)} L/h`],
            ['Scale', `${this.num(data.scale, 3)} L/pulse`],
            ['Elapsed hours', this.grouped(data.elapsed_hours)]
        ];
        for (const text of data.warnings || []) {
            rows.push(['Warning', text]);
        }
        for (const [label, value] of rows) {
            const row = document.createElement('tr');
            for (const cellText of [label, value]) {
                const cell = document.createElement('td');
                cell.textContent = cellText;
                row.appendChild(cell);
            }
            meter.appendChild(row);
        }

        const body = document.getElementById('waterTagBody');
        body.replaceChildren();
        const tags = [...(data.tags || [])];
        for (const line of data.lines || []) {
            tags.push(...(line.tags || []));
        }
        for (const tag of tags) {
            const row = document.createElement('tr');
            for (const text of [tag.group, tag.name, tag.value]) {
                const cell = document.createElement('td');
                cell.textContent = text;
                row.appendChild(cell);
            }
            body.appendChild(row);
        }
    },

    literRow(bucket, literKey, pulseKey) {
        if (!bucket) return '—';
        return `${this.num(bucket[literKey], 3)} L · ${this.grouped(bucket[pulseKey])} pulses`;
    },

    grouped(value) {
        const n = Number(value);
        if (!Number.isFinite(n)) return '—';
        return n.toLocaleString('en-ZA');
    },

    num(value, digits) {
        const n = Number(value);
        if (!Number.isFinite(n)) return '—';
        return digits === undefined ? String(n) : n.toFixed(digits);
    }
};

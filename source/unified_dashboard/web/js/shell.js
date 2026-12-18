// ============================================================
// Shell.js — Navigation, Menu, and Layout Management
// ============================================================

class Shell {
    constructor() {
        this.currentMachine = null;
        this.currentSubItem = null;
        this.machines = [];
        this.waterPages = [
            { id: 'monitor', name: 'Monitor', icon: '📊' },
            { id: 'technical', name: 'Technical', icon: '🔧' }
        ];
        this.init();
    }

    async init() {
        this.updateTime();
        setInterval(() => this.updateTime(), 1000);
        
        this.renderPlantList();
        await this.loadMachines();
        this.setupEventListeners();

        // Keep sidebar status badges current; the list itself is built once.
        setInterval(() => this.refreshStatuses(), 5000);
    }

    async refreshStatuses() {
        try {
            const response = await fetch('/api/machines');
            if (!response.ok) return;
            const data = await response.json();
            for (const machineStatus of data.machines || []) {
                const id = machineStatus.machine.id;
                const badge = document.querySelector(
                    `.machine-item[data-machine-id="${CSS.escape(id)}"] .machine-status`);
                if (!badge) continue;
                const status = machineStatus.status || 'OFFLINE';
                badge.className = `machine-status ${status.toLowerCase()}`;
                badge.textContent = status;
            }
        } catch (error) {
            console.warn('Status refresh failed:', error);
        }
    }

    updateTime() {
        const now = new Date();
        const timeStr = now.toLocaleTimeString('en-ZA', { 
            hour: '2-digit', 
            minute: '2-digit', 
            second: '2-digit',
            timeZone: 'Africa/Johannesburg'
        });
        const dateStr = now.toLocaleDateString('en-ZA', {
            weekday: 'short',
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            timeZone: 'Africa/Johannesburg'
        });
        document.getElementById('currentTime').textContent = `${dateStr} ${timeStr}`;
    }

    async loadMachines() {
        try {
            const response = await fetch('/api/machines');
            if (!response.ok) throw new Error('Failed to load machines');
            
            const data = await response.json();
            this.machines = data.machines || [];
            
            this.renderMachineList();
            
            // Auto-select first machine
            if (this.machines.length > 0) {
                this.selectMachine(this.machines[0].machine.id, 'dashboard');
            }
        } catch (error) {
            console.error('Error loading machines:', error);
            this.showError('Failed to load machine list');
        }
    }

    renderMachineList() {
        const machineList = document.getElementById('machineList');
        machineList.innerHTML = '';

        for (const machineStatus of this.machines) {
            const machine = machineStatus.machine;
            const li = document.createElement('li');
            li.className = 'machine-item';
            li.dataset.machineId = machine.id;

            const header = document.createElement('div');
            header.className = 'machine-header';
            
            const nameSpan = document.createElement('span');
            nameSpan.innerHTML = `${machine.icon} ${machine.name}`;
            
            const statusSpan = document.createElement('span');
            statusSpan.className = `machine-status ${machineStatus.status.toLowerCase()}`;
            statusSpan.textContent = machineStatus.status;

            header.appendChild(nameSpan);
            header.appendChild(statusSpan);

            header.addEventListener('click', () => {
                li.classList.toggle('expanded');
            });

            li.appendChild(header);

            // Sub-items
            const subList = document.createElement('ul');
            subList.className = 'subitems-list';

            if (machine.sub_items && machine.sub_items.length > 0) {
                for (const subItem of machine.sub_items) {
                    const subLi = document.createElement('li');
                    subLi.className = 'subitem';
                    subLi.dataset.subItemId = subItem.id;
                    subLi.innerHTML = `${subItem.icon} ${subItem.name}`;
                    
                    subLi.addEventListener('click', (e) => {
                        e.stopPropagation();
                        this.selectMachine(machine.id, subItem.id);
                    });

                    subList.appendChild(subLi);
                }
            }

            li.appendChild(subList);
            machineList.appendChild(li);
        }
    }

    selectMachine(machineId, subItemId = 'dashboard') {
        this.currentMachine = machineId;
        this.currentSubItem = subItemId;

        UtilitiesPage.stop();
        document.getElementById('nav-utilities')?.classList.remove('active');

        // Update active states in sidebar
        document.querySelectorAll('.machine-item').forEach(item => {
            item.classList.toggle('active', item.dataset.machineId === machineId);
        });

        document.querySelectorAll('.subitem').forEach(item => {
            item.classList.toggle('active', item.dataset.subItemId === subItemId);
        });

        // Update breadcrumb
        const machine = this.machines.find(m => m.machine.id === machineId)?.machine;
        const subItem = machine?.sub_items?.find(s => s.id === subItemId);
        if (machine) {
            document.getElementById('breadcrumb').innerHTML = 
                `<span>${machine.icon} ${machine.name}</span> 
                 <span style="margin: 0 8px;">/</span> 
                 <span>${subItem?.icon || '📊'} ${subItem?.name || 'Dashboard'}</span>`;
        }

        // Show/hide views
        document.querySelectorAll('.view-content').forEach(view => {
            view.style.display = 'none';
        });
        const viewId = `view-${subItemId}`;
        const viewElement = document.getElementById(viewId);
        if (viewElement) {
            viewElement.style.display = 'block';
        }

        // Load content based on subitem
        this.loadSubItemContent(machineId, subItemId);
    }

    async loadSubItemContent(machineId, subItemId, showLoadingIndicator = true) {
        if (showLoadingIndicator) {
            this.showLoading(true);
        }

        try {
            let endpoint = '';
            let contentLoader = null;

            switch (subItemId) {
                case 'dashboard':
                    endpoint = `/api/machines/${machineId}/dashboard`;
                    contentLoader = Dashboard.render.bind(Dashboard);
                    break;
                case 'reporting':
                    endpoint = Reporting.endpoint(machineId);
                    contentLoader = Reporting.render.bind(Reporting);
                    break;
                case 'analytics':
                    endpoint = `/api/machines/${machineId}/analytics?days=30`;
                    contentLoader = Analytics.render.bind(Analytics);
                    break;
                case 'maintenance':
                    endpoint = `/api/machines/${machineId}/maintenance`;
                    contentLoader = Maintenance.render.bind(Maintenance);
                    break;
                default:
                    this.showLoading(false);
                    return;
            }

            if (!endpoint) {
                this.showLoading(false);
                return;
            }

            const response = await fetch(endpoint);
            if (!response.ok) {
                // The server explains refused requests, such as a shift that has not started.
                const body = await response.json().catch(() => ({}));
                throw new Error(body.error || `Failed to load ${subItemId} data`);
            }

            const data = await response.json();
            
            if (contentLoader) {
                contentLoader(data, machineId);
            }

            if (showLoadingIndicator) {
                this.showLoading(false);
            }
        } catch (error) {
            console.error(`Error loading ${subItemId}:`, error);
            this.showLoading(false);
            this.showError(`Failed to load ${subItemId}: ${error.message}`);
            if (subItemId === 'reporting') {
                Reporting.syncControls();
            }
        }
    }

    showLoading(visible) {
        document.getElementById('loadingSpinner').style.display = visible ? 'flex' : 'none';
    }

    showError(message) {
        const errorDiv = document.getElementById('errorMessage');
        document.getElementById('errorText').textContent = message;
        errorDiv.style.display = 'block';
        setTimeout(() => {
            errorDiv.style.display = 'none';
        }, 5000);
    }

    setupEventListeners() {
        // Tab buttons in maintenance view
        document.querySelectorAll('.tab-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                // Load tab content
                Maintenance.switchTab(btn.dataset.tab);
            });
        });

        // Report shift picker and exports
        Reporting.setupControls(() => {
            if (this.currentMachine && this.currentSubItem === 'reporting') {
                this.loadSubItemContent(this.currentMachine, 'reporting');
            }
        });

    }

    renderPlantList() {
        const plantList = document.getElementById('plantList');
        if (!plantList) return;
        plantList.replaceChildren();

        const li = document.createElement('li');
        li.className = 'machine-item';
        li.id = 'nav-utilities';
        li.dataset.plantId = 'water';

        const header = document.createElement('div');
        header.className = 'machine-header';
        const name = document.createElement('span');
        name.textContent = '💧 Water';
        header.appendChild(name);
        header.addEventListener('click', () => {
            li.classList.toggle('expanded');
        });
        li.appendChild(header);

        const subList = document.createElement('ul');
        subList.className = 'subitems-list';
        for (const page of this.waterPages) {
            const subLi = document.createElement('li');
            subLi.className = 'subitem';
            subLi.dataset.subItemId = `water-${page.id}`;
            subLi.textContent = `${page.icon} ${page.name}`;
            subLi.addEventListener('click', (event) => {
                event.stopPropagation();
                this.showUtilities(page.id);
            });
            subList.appendChild(subLi);
        }
        li.appendChild(subList);
        plantList.appendChild(li);
    }

    showUtilities(pageId = 'monitor') {
        const page = this.waterPages.find(item => item.id === pageId) || this.waterPages[0];
        this.currentMachine = null;
        this.currentSubItem = `water-${page.id}`;

        document.querySelectorAll('.machine-item').forEach(item => {
            item.classList.toggle('active', item.id === 'nav-utilities');
        });
        document.getElementById('nav-utilities')?.classList.add('expanded');
        document.querySelectorAll('.subitem').forEach(item => {
            item.classList.toggle('active', item.dataset.subItemId === this.currentSubItem);
        });

        document.getElementById('breadcrumb').textContent = `💧 Water / ${page.name}`;
        document.querySelectorAll('.view-content').forEach(view => {
            view.style.display = 'none';
        });
        const view = document.getElementById('view-utilities');
        if (view) {
            view.style.display = 'block';
        }
        UtilitiesPage.start();
        UtilitiesPage.show(page.id);
    }
}

// API helpers
const API = {
    async fetch(path) {
        const response = await fetch(path);
        if (!response.ok) throw new Error(`API error: ${response.status}`);
        return response.json();
    },

    fmtNum: (num) => {
        return num.toLocaleString('en-ZA');
    },

    fmtTime: (isoString) => {
        const date = new Date(isoString);
        return date.toLocaleTimeString('en-ZA', { 
            hour: '2-digit', 
            minute: '2-digit', 
            hour12: false 
        });
    },

    fmtDate: (isoString) => {
        const date = new Date(isoString);
        return date.toLocaleDateString('en-ZA');
    },

    fmtSeconds: (seconds) => {
        const hrs = Math.floor(seconds / 3600);
        const mins = Math.floor((seconds % 3600) / 60);
        if (hrs > 0) return `${hrs}h ${mins}m`;
        return `${mins}m`;
    }
};

// Initialize shell on page load
let shell;
document.addEventListener('DOMContentLoaded', () => {
    shell = new Shell();
});

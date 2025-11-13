const API_BASE = 'http://localhost:8080';

let metricsChart;
let lastMetrics = { total_queries: 0, backend_selections: {} };

document.addEventListener('DOMContentLoaded', function() {
    initializeChart();
    loadData();
    setInterval(loadData, 5000); // Update every 5 seconds

    document.getElementById('updateStrategyBtn').addEventListener('click', updateStrategy);
    document.getElementById('addBackendForm').addEventListener('submit', addBackend);
});

function initializeChart() {
    const ctx = document.getElementById('metricsChart').getContext('2d');
    metricsChart = new Chart(ctx, {
        type: 'bar',
        data: {
            labels: [],
            datasets: [{
                label: 'Backend Selections',
                data: [],
                backgroundColor: 'rgba(54, 162, 235, 0.5)',
                borderColor: 'rgba(54, 162, 235, 1)',
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            scales: {
                y: {
                    beginAtZero: true
                }
            },
            plugins: {
                title: {
                    display: true,
                    text: 'Backend Usage Distribution'
                }
            }
        }
    });
}

async function loadData() {
    try {
        await Promise.all([
            loadBackends(),
            loadMetrics(),
            loadLogs()
        ]);
    } catch (error) {
        console.error('Error loading data:', error);
        showError('Failed to load data. Please check if the backend is running.');
    }
}

async function loadBackends() {
    try {
        const response = await fetch(`${API_BASE}/backends`);
        if (!response.ok) throw new Error('Failed to fetch backends');
        const backends = await response.json();

        const tbody = document.getElementById('backendsBody');
        tbody.innerHTML = '';

        backends.forEach(backend => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${backend.id}</td>
                <td>${backend.address}</td>
                <td>${backend.port}</td>
                <td>${backend.weight}</td>
                <td>
                    <span class="badge ${backend.healthy ? 'bg-success' : 'bg-danger'}">
                        <i class="fas ${backend.healthy ? 'fa-check-circle' : 'fa-times-circle'}"></i>
                        ${backend.healthy ? 'Healthy' : 'Unhealthy'}
                    </span>
                </td>
                <td>${backend.latency ? backend.latency / 1000000 : 'N/A'} ms</td>
                <td>${new Date(backend.last_seen).toLocaleString()}</td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        console.error('Error loading backends:', error);
        document.getElementById('backendsBody').innerHTML = '<tr><td colspan="7" class="text-danger">Error loading backends</td></tr>';
    }
}

async function loadMetrics() {
    try {
        const response = await fetch(`${API_BASE}/metrics`);
        if (!response.ok) throw new Error('Failed to fetch metrics');
        const metrics = await response.json();

        // Update chart
        const labels = Object.keys(metrics.backend_selections);
        const data = Object.values(metrics.backend_selections);

        metricsChart.data.labels = labels;
        metricsChart.data.datasets[0].data = data;
        metricsChart.update();

        lastMetrics = metrics;
    } catch (error) {
        console.error('Error loading metrics:', error);
    }
}

async function loadLogs() {
    try {
        const response = await fetch(`${API_BASE}/logs`);
        if (!response.ok) throw new Error('Failed to fetch logs');
        const logs = await response.json();

        const container = document.getElementById('logsContainer');
        container.innerHTML = '';

        logs.slice(-20).reverse().forEach(log => {
            const logEntry = document.createElement('div');
            logEntry.className = 'log-entry';
            logEntry.innerHTML = `
                <small class="text-muted">${new Date(log.timestamp).toLocaleString()}</small>
                <span class="log-message">${log.message}</span>
            `;
            container.appendChild(logEntry);
        });
    } catch (error) {
        console.error('Error loading logs:', error);
        document.getElementById('logsContainer').innerHTML = '<div class="text-danger">Error loading logs</div>';
    }
}

async function updateStrategy() {
    const strategy = document.getElementById('strategySelect').value;
    try {
        const response = await fetch(`${API_BASE}/strategy`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ strategy }),
        });

        if (!response.ok) throw new Error('Failed to update strategy');

        showSuccess('Strategy updated successfully!');
        loadData(); // Refresh data
    } catch (error) {
        console.error('Error updating strategy:', error);
        showError('Failed to update strategy');
    }
}

async function addBackend(event) {
    event.preventDefault();

    const backend = {
        id: document.getElementById('backendId').value,
        address: document.getElementById('backendAddress').value,
        port: parseInt(document.getElementById('backendPort').value),
        weight: parseInt(document.getElementById('backendWeight').value),
    };

    try {
        const response = await fetch(`${API_BASE}/backends`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(backend),
        });

        if (!response.ok) throw new Error('Failed to add backend');

        showSuccess('Backend added successfully!');
        document.getElementById('addBackendForm').reset();
        loadData(); // Refresh data
    } catch (error) {
        console.error('Error adding backend:', error);
        showError('Failed to add backend');
    }
}

function showSuccess(message) {
    showAlert(message, 'success');
}

function showError(message) {
    showAlert(message, 'danger');
}

function showAlert(message, type) {
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type} alert-dismissible fade show position-fixed`;
    alertDiv.style.cssText = 'top: 20px; right: 20px; z-index: 9999; min-width: 300px;';
    alertDiv.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    document.body.appendChild(alertDiv);

    setTimeout(() => {
        alertDiv.remove();
    }, 5000);
}

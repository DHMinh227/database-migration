const API_URL = 'http://localhost:8080';
let currentAssetId = null;

// Initialization
document.addEventListener('DOMContentLoaded', () => {
    fetchAssets();

    // Event Listeners
    document.getElementById('btn-add-asset').addEventListener('click', () => {
        document.getElementById('form-add-asset').reset();
        openModal('modal-add');
    });

    document.getElementById('form-add-asset').addEventListener('submit', async (e) => {
        e.preventDefault();
        await createAsset();
    });

    document.getElementById('btn-start-scan').addEventListener('click', async () => {
        await startScan();
    });
});

// Utilities
function openModal(id) {
    document.getElementById(id).classList.add('show');
}

function closeModal(id) {
    document.getElementById(id).classList.remove('show');
}

function showToast(message, type = 'info') {
    const container = document.getElementById('toast-container');
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.innerHTML = `<i class="fa-solid ${type === 'error' ? 'fa-circle-exclamation' : 'fa-circle-check'}"></i> ${message}`;
    container.appendChild(toast);
    setTimeout(() => {
        toast.style.opacity = '0';
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

// API Calls
async function fetchAssets() {
    try {
        const response = await fetch(`${API_URL}/assets`);
        const assets = await response.json();
        renderAssets(assets || []);
    } catch (error) {
        showToast('Failed to fetch assets', 'error');
    }
}

async function createAsset() {
    const name = document.getElementById('asset-name').value;
    const type = document.getElementById('asset-type').value;

    try {
        const response = await fetch(`${API_URL}/assets`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, type })
        });
        
        if (!response.ok) throw new Error(await response.text());
        
        showToast('Asset created successfully', 'success');
        closeModal('modal-add');
        fetchAssets();
    } catch (error) {
        showToast(`Error: ${error.message}`, 'error');
    }
}

async function deleteAsset(id) {
    if (!confirm('Are you sure you want to delete this asset?')) return;
    
    try {
        const response = await fetch(`${API_URL}/assets/${id}`, {
            method: 'DELETE'
        });
        
        if (!response.ok) throw new Error(await response.text());
        
        showToast('Asset deleted successfully', 'success');
        fetchAssets();
    } catch (error) {
        showToast(`Error: ${error.message}`, 'error');
    }
}

async function openScanModal(assetId, assetName) {
    currentAssetId = assetId;
    document.getElementById('scan-modal-title').textContent = `Scans for ${assetName}`;
    openModal('modal-scan');
    fetchScanResults(assetId);
}

async function startScan() {
    if (!currentAssetId) return;
    
    const scanType = document.getElementById('scan-type').value;
    const btn = document.getElementById('btn-start-scan');
    btn.disabled = true;
    btn.innerHTML = '<i class="fa-solid fa-spinner fa-spin"></i> Scanning...';

    try {
        const response = await fetch(`${API_URL}/assets/${currentAssetId}/scan`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ scan_type: scanType })
        });
        
        if (!response.ok) throw new Error(await response.text());
        
        showToast('Scan initiated', 'success');
        // Give it a moment then fetch results
        setTimeout(() => fetchScanResults(currentAssetId), 1500);
    } catch (error) {
        showToast(`Scan Error: ${error.message}`, 'error');
    } finally {
        btn.disabled = false;
        btn.innerHTML = 'Start Scan';
    }
}

async function fetchScanResults(assetId) {
    const list = document.getElementById('scan-results-list');
    list.innerHTML = '<p style="color: var(--text-muted)"><i class="fa-solid fa-circle-notch fa-spin"></i> Loading results...</p>';
    
    try {
        const response = await fetch(`${API_URL}/assets/${assetId}/results`);
        if (!response.ok) throw new Error();
        
        const results = await response.json();
        
        if (!results || results.length === 0) {
            list.innerHTML = '<p style="color: var(--text-muted)">No scan results found for this asset.</p>';
            return;
        }

        list.innerHTML = '';
        results.forEach(res => {
            const div = document.createElement('div');
            div.className = 'result-item';
            div.innerHTML = `
                <div style="margin-bottom: 8px"><strong>Type:</strong> <span style="text-transform: uppercase; color: var(--primary)">${res.scan_type || 'Unknown'}</span></div>
                <pre style="background: rgba(0,0,0,0.3); padding: 10px; border-radius: 5px; font-size: 0.85rem; overflow-x: auto; color: #e2e8f0">${JSON.stringify(res, null, 2)}</pre>
            `;
            list.appendChild(div);
        });
    } catch (error) {
        list.innerHTML = '<p style="color: var(--danger)">Failed to load results</p>';
    }
}

// Rendering
function renderAssets(assets) {
    const tbody = document.getElementById('assets-tbody');
    tbody.innerHTML = '';

    assets.forEach(asset => {
        const tr = document.createElement('tr');
        const d = new Date(asset.created_at);
        const dateStr = d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
        
        const statusClass = asset.status === 'active' ? 'badge-active' : 'badge-inactive';
        
        tr.innerHTML = `
            <td style="font-weight: 500">${asset.name}</td>
            <td style="text-transform: capitalize">${asset.type}</td>
            <td><span class="badge ${statusClass}">${asset.status}</span></td>
            <td style="color: var(--text-muted); font-size: 0.9rem">${dateStr}</td>
            <td>
                <button class="btn-icon success" onclick="openScanModal('${asset.id}', '${asset.name}')" title="Scan Asset"><i class="fa-solid fa-radar"></i></button>
                <button class="btn-icon danger" onclick="deleteAsset('${asset.id}')" title="Delete Asset"><i class="fa-solid fa-trash"></i></button>
            </td>
        `;
        tbody.appendChild(tr);
    });
}

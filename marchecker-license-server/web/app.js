let csrfToken = '';
let currentUser = null;
let currentTab = 'licenses';

const el = (id) => document.getElementById(id);

async function apiFetch(url, opts = {}) {
  const headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
  if (csrfToken && opts.method && opts.method !== 'GET') {
    headers['X-CSRF-Token'] = csrfToken;
  }
  const res = await fetch(url, { ...opts, headers, credentials: 'same-origin' });
  const data = await res.json().catch(() => ({ ok: false, message: 'Unexpected server response' }));
  if (!res.ok) throw new Error(data.message || `HTTP ${res.status}`);
  return data;
}

function escapeHtml(s) {
  return String(s ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function canWrite() {
  return currentUser && (currentUser.role === 'admin' || currentUser.role === 'superadmin');
}
function isSuper() {
  return currentUser && currentUser.role === 'superadmin';
}

function fmtDate(iso) {
  if (!iso) return 'Never';
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
}

function showModal(html) {
  el('modal-content').innerHTML = html;
  el('modal-backdrop').classList.remove('hidden');
}
function closeModal() {
  el('modal-backdrop').classList.add('hidden');
  el('modal-content').innerHTML = '';
}
el('modal-backdrop').addEventListener('click', (e) => {
  if (e.target === el('modal-backdrop')) closeModal();
});

async function init() {
  try {
    const me = await apiFetch('/api/v1/admin/me');
    onLoggedIn(me);
  } catch {
    el('login-view').classList.remove('hidden');
    el('app-view').classList.add('hidden');
  }
}

function onLoggedIn(data) {
  currentUser = data.user;
  csrfToken = data.csrfToken;
  el('login-view').classList.add('hidden');
  el('app-view').classList.remove('hidden');
  el('whoami').textContent = `${currentUser.username} (${currentUser.role})`;
  el('nav-users').classList.toggle('hidden', !isSuper());
  el('create-btn').classList.toggle('hidden', !canWrite());
  refreshAll();
}

el('login-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  el('login-err').classList.add('hidden');
  try {
    const data = await apiFetch('/api/v1/admin/login', {
      method: 'POST',
      body: JSON.stringify({
        username: el('login-user').value.trim(),
        password: el('login-pass').value,
      }),
    });
    onLoggedIn(data);
  } catch (err) {
    el('login-err').textContent = err.message;
    el('login-err').classList.remove('hidden');
  }
});

el('logout-btn').addEventListener('click', async () => {
  try { await apiFetch('/api/v1/admin/logout', { method: 'POST' }); } catch {}
  csrfToken = '';
  currentUser = null;
  el('app-view').classList.add('hidden');
  el('login-view').classList.remove('hidden');
});

document.querySelectorAll('.nav-btn').forEach((btn) => {
  btn.addEventListener('click', () => {
    currentTab = btn.dataset.tab;
    document.querySelectorAll('.nav-btn').forEach((b) => b.classList.toggle('active', b === btn));
    ['licenses', 'audit', 'users'].forEach((t) => el(`tab-${t}`).classList.toggle('hidden', t !== currentTab));
    el('page-title').textContent = btn.textContent;
    refreshAll();
  });
});

el('refresh-btn').addEventListener('click', refreshAll);
el('search-input').addEventListener('input', () => loadLicenses());
el('status-filter').addEventListener('change', () => loadLicenses());

async function refreshAll() {
  await loadStats();
  if (currentTab === 'licenses') await loadLicenses();
  if (currentTab === 'audit') await loadAudit();
  if (currentTab === 'users' && isSuper()) await loadUsers();
}

async function loadStats() {
  try {
    const data = await apiFetch('/api/v1/admin/stats');
    const s = data.stats;
    el('key-id').textContent = `KeyID: ${data.keyId}`;
    el('stats-row').innerHTML = [
      ['Total', s.totalLicenses],
      ['Active', s.activeLicenses],
      ['Pending', s.pendingLicenses],
      ['Expired', s.expiredLicenses],
      ['Blocked / Revoked', s.blockedLicenses + s.revokedLicenses],
      ['Activations', s.totalActivations],
    ].map(([l, v]) => `<div class="stat"><div class="label">${l}</div><div class="val">${v}</div></div>`).join('');
  } catch {}
}

async function loadLicenses() {
  const q = encodeURIComponent(el('search-input').value.trim());
  const st = encodeURIComponent(el('status-filter').value);
  const data = await apiFetch(`/api/v1/admin/licenses?status=${st}&q=${q}`);
  const rows = data.licenses || [];
  el('licenses-tbody').innerHTML = rows.length === 0
    ? `<tr><td colspan="7" class="muted">No licenses found.</td></tr>`
    : rows.map((l) => `
      <tr>
        <td class="mono">${escapeHtml(l.keyPrefix)}</td>
        <td>${escapeHtml(l.type)}</td>
        <td><span class="badge badge-${escapeHtml(l.status)}">${escapeHtml(l.status)}</span></td>
        <td>${l.activeDevices} / ${l.maxDevices}</td>
        <td class="small">${l.expiresAt ? fmtDate(l.expiresAt) : 'Lifetime'}</td>
        <td class="small">${escapeHtml(l.customerEmail || '—')}<div class="muted tiny">${escapeHtml(l.notes)}</div></td>
        <td>
          <div class="row-actions">
            <button class="btn-secondary btn-sm" data-act="devices" data-id="${l.id}">Devices</button>
            ${canWrite() && l.status !== 'revoked' ? `<button class="btn-secondary btn-sm" data-act="renew" data-id="${l.id}">Renew</button>` : ''}
            ${canWrite() && l.status === 'blocked' ? `<button class="btn-secondary btn-sm" data-act="unblock" data-id="${l.id}">Unblock</button>` : ''}
            ${canWrite() && l.status !== 'blocked' && l.status !== 'revoked' ? `<button class="btn-danger btn-sm" data-act="block" data-id="${l.id}">Block</button>` : ''}
            ${isSuper() && l.status !== 'revoked' ? `<button class="btn-danger btn-sm" data-act="revoke" data-id="${l.id}">Revoke</button>` : ''}
          </div>
        </td>
      </tr>
    `).join('');

  el('licenses-tbody').querySelectorAll('button[data-act]').forEach((b) => {
    b.addEventListener('click', () => handleLicenseAction(b.dataset.act, b.dataset.id));
  });
}

async function handleLicenseAction(act, id) {
  if (act === 'devices') {
    const data = await apiFetch(`/api/v1/admin/licenses/${id}/activations`);
    const list = data.activations || [];
    showModal(`
      <h3>Device Activations</h3>
      <div class="table-wrap">
        <table>
          <thead><tr><th>Device ID</th><th>Label / Ver</th><th>Last seen</th><th>Status</th><th></th></tr></thead>
          <tbody>
            ${list.length === 0 ? '<tr><td colspan="5" class="muted">No activations yet.</td></tr>' : list.map((a) => `
              <tr>
                <td class="mono tiny">${escapeHtml(a.deviceId.slice(0, 14))}…</td>
                <td class="small">${escapeHtml(a.deviceLabel || '—')} <span class="muted">v${escapeHtml(a.appVersion)}</span></td>
                <td class="tiny">${fmtDate(a.lastSeenAt)}</td>
                <td>${a.deactivatedAt ? '<span class="badge badge-revoked">deactivated</span>' : '<span class="badge badge-active">active</span>'}</td>
                <td>${!a.deactivatedAt && canWrite() ? `<button class="btn-danger btn-sm" data-deact="${escapeHtml(a.deviceId)}">Deactivate</button>` : ''}</td>
              </tr>`).join('')}
          </tbody>
        </table>
      </div>
      <div class="modal-foot"><button class="btn-secondary" id="m-close">Close</button></div>
    `);
    el('m-close').onclick = closeModal;
    el('modal-content').querySelectorAll('button[data-deact]').forEach((btn) => {
      btn.onclick = async () => {
        await apiFetch(`/api/v1/admin/licenses/${id}/deactivate`, { method: 'POST', body: JSON.stringify({ deviceId: btn.dataset.deact }) });
        handleLicenseAction('devices', id);
        loadStats();
        loadLicenses();
      };
    });
    return;
  }
  if (act === 'renew') {
    showModal(`
      <h3>Renew / Extend License</h3>
      <label>Add days <input id="rn-days" type="number" min="0" value="30" /></label>
      <label>Upgrade tier
        <select id="rn-type">
          <option value="">Keep current</option>
          <option value="monthly">Monthly</option>
          <option value="yearly">Yearly</option>
          <option value="lifetime">Lifetime</option>
        </select>
      </label>
      <label>Max devices (optional) <input id="rn-dev" type="number" min="0" placeholder="Leave blank to keep" /></label>
      <div class="modal-foot">
        <button class="btn-secondary" id="m-close">Cancel</button>
        <button class="btn-primary" id="m-save">Apply</button>
      </div>
    `);
    el('m-close').onclick = closeModal;
    el('m-save').onclick = async () => {
      await apiFetch(`/api/v1/admin/licenses/${id}/renew`, {
        method: 'POST',
        body: JSON.stringify({
          addDays: Number(el('rn-days').value || 0),
          upgradeToType: el('rn-type').value || undefined,
          newMaxDevices: Number(el('rn-dev').value || 0) || undefined,
        }),
      });
      closeModal();
      refreshAll();
    };
    return;
  }
  if (act === 'revoke' && !confirm('Permanently revoke this license? This cannot be undone.')) return;
  await apiFetch(`/api/v1/admin/licenses/${id}/${act}`, { method: 'POST', body: '{}' });
  refreshAll();
}

el('create-btn').addEventListener('click', () => {
  showModal(`
    <h3>Create License Key(s)</h3>
    <label>Type
      <select id="cr-type">
        <option value="monthly">Monthly (30 days)</option>
        <option value="yearly">Yearly (365 days)</option>
        <option value="lifetime">Lifetime</option>
      </select>
    </label>
    <label>Max devices <input id="cr-max" type="number" min="1" max="1000" value="1" /></label>
    <label>Quantity (batch 1–100) <input id="cr-count" type="number" min="1" max="100" value="1" /></label>
    <label>Customer email <input id="cr-email" type="email" placeholder="user@example.com" /></label>
    <label>Notes <input id="cr-notes" type="text" placeholder="Order #1024" /></label>
    <div id="cr-err" class="error hidden"></div>
    <div class="modal-foot">
      <button class="btn-secondary" id="m-close">Cancel</button>
      <button class="btn-primary" id="m-create">Generate</button>
    </div>
  `);
  el('m-close').onclick = closeModal;
  el('m-create').onclick = async () => {
    try {
      const data = await apiFetch('/api/v1/admin/licenses', {
        method: 'POST',
        body: JSON.stringify({
          type: el('cr-type').value,
          maxDevices: Number(el('cr-max').value || 1),
          count: Number(el('cr-count').value || 1),
          customerEmail: el('cr-email').value.trim(),
          notes: el('cr-notes').value.trim(),
        }),
      });
      const keys = (data.created || []).map((x) => x.rawKey).join('\n');
      showModal(`
        <h3>Keys Generated (${data.created.length})</h3>
        <p class="small muted">Copy and deliver these keys now — only SHA-256 hashes are retained on the server.</p>
        <div class="key-box" id="new-keys">${escapeHtml(keys)}</div>
        <div class="modal-foot">
          <button class="btn-secondary" id="m-copy">Copy all</button>
          <button class="btn-primary" id="m-close">Done</button>
        </div>
      `);
      el('m-copy').onclick = () => navigator.clipboard?.writeText(keys);
      el('m-close').onclick = () => { closeModal(); refreshAll(); };
    } catch (err) {
      el('cr-err').textContent = err.message;
      el('cr-err').classList.remove('hidden');
    }
  };
});

async function loadAudit() {
  const data = await apiFetch('/api/v1/admin/audit');
  el('audit-tbody').innerHTML = (data.logs || []).map((g) => `
    <tr>
      <td class="tiny">${fmtDate(g.eventTime)}</td>
      <td class="mono small">${escapeHtml(g.action)}</td>
      <td>${escapeHtml(g.actor)}</td>
      <td class="mono tiny">${g.licenseId ? escapeHtml(g.licenseId.slice(0, 8)) : '—'}</td>
      <td class="mono tiny">${g.deviceId ? escapeHtml(g.deviceId.slice(0, 10)) : '—'}</td>
      <td class="mono tiny">${escapeHtml(g.ipAddress || '—')}</td>
      <td><span class="badge ${g.success ? 'badge-active' : 'badge-blocked'}">${g.success ? 'ok' : 'denied'}</span> <span class="tiny muted">${escapeHtml(g.message)}</span></td>
    </tr>
  `).join('');
}

async function loadUsers() {
  const data = await apiFetch('/api/v1/admin/users');
  el('users-tbody').innerHTML = (data.users || []).map((u) => `
    <tr>
      <td class="mono">${escapeHtml(u.username)}</td>
      <td><span class="badge badge-pending">${escapeHtml(u.role)}</span></td>
      <td class="tiny">${fmtDate(u.createdAt)}</td>
      <td class="tiny">${u.lastLoginAt ? fmtDate(u.lastLoginAt) : 'Never'}</td>
    </tr>
  `).join('');
}

el('add-user-btn')?.addEventListener('click', () => {
  showModal(`
    <h3>Create Admin User</h3>
    <label>Username <input id="au-user" type="text" required /></label>
    <label>Password (10+ chars) <input id="au-pass" type="password" required /></label>
    <label>Role
      <select id="au-role">
        <option value="viewer">viewer (read-only)</option>
        <option value="admin">admin (manage keys & devices)</option>
        <option value="superadmin">superadmin (full access + revoke)</option>
      </select>
    </label>
    <div id="au-err" class="error hidden"></div>
    <div class="modal-foot">
      <button class="btn-secondary" id="m-close">Cancel</button>
      <button class="btn-primary" id="m-save">Create</button>
    </div>
  `);
  el('m-close').onclick = closeModal;
  el('m-save').onclick = async () => {
    try {
      await apiFetch('/api/v1/admin/users', {
        method: 'POST',
        body: JSON.stringify({
          username: el('au-user').value.trim(),
          password: el('au-pass').value,
          role: el('au-role').value,
        }),
      });
      closeModal();
      loadUsers();
    } catch (err) {
      el('au-err').textContent = err.message;
      el('au-err').classList.remove('hidden');
    }
  };
});

init();

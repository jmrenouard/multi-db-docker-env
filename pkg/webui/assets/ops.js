// Operations & Proxies UI controller: Backup/Restore, Client Access, Proxies Inspector.
(function () {
  'use strict';

  const root = document.getElementById('ops-root');
  if (!root) return;

  const $ = (id) => document.getElementById(id);
  const mdb = () => window.MDB || {};

  const state = {
    viewActive: false,
    subTab: 'backups',
    availableEnvs: [],
    backups: [],
    jobs: [],
    activeJobId: '',
    jobTimer: null,
    confirm: null,
  };

  // Build DOM nodes strictly via textContent (zero raw HTML parsing).
  function el(tag, attrs, ...kids) {
    const node = document.createElement(tag);
    if (attrs) {
      for (const [k, v] of Object.entries(attrs)) {
        if (v == null || v === false) continue;
        if (k === 'class') node.className = v;
        else if (k === 'text') node.textContent = String(v);
        else if (k === 'onClick') node.addEventListener('click', v);
        else if (k === 'disabled') node.disabled = Boolean(v);
        else node.setAttribute(k, String(v));
      }
    }
    kids.flat().forEach((c) => {
      if (c != null && c !== false) node.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
    });
    return node;
  }

  function clear(node) { if (node) node.textContent = ''; }
  function toast(msg, kind) { if (typeof mdb().toast === 'function') mdb().toast(msg, kind || 'info'); }
  function setError(msg) { const b = $('ops-error-banner'); if (b) { b.textContent = msg || ''; b.hidden = !msg; } }

  // Call backend JSON API through window.MDB.api with fetch fallback.
  async function api(path, opts) {
    if (typeof mdb().api === 'function') return mdb().api(path, opts);
    const req = Object.assign({ headers: {} }, opts || {});
    if (req.body && typeof req.body === 'object') {
      req.headers['Content-Type'] = 'application/json';
      req.body = JSON.stringify(req.body);
    }
    const res = await fetch(path, req);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || 'HTTP ' + res.status), { status: res.status, data });
    return data;
  }

  function fmtBytes(n) {
    let x = Number(n);
    if (!Number.isFinite(x) || x <= 0) return '0 B';
    const u = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    while (x >= 1024 && i < u.length - 1) { x /= 1024; i += 1; }
    return (i === 0 ? x.toFixed(0) : x.toFixed(x >= 100 ? 0 : 1)) + ' ' + u[i];
  }

  function fmtTime(iso) {
    if (!iso) return '-';
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? String(iso) : d.toISOString().replace('T', ' ').slice(0, 19) + 'Z';
  }

  function badgeTone(val) {
    const s = String(val || '').toUpperCase();
    if (/^(UP|OPEN|SUCCEEDED|RUNNING|PRIMARY|RW)$/.test(s)) return 'grn';
    if (/^(DOWN|FAILED|MAINT|ERROR)$/.test(s)) return 'red';
    if (/^(RO|SECONDARY|STANDBY|HAPROXY|TRAEFIK|PGPOOL)$/.test(s)) return 'cyan';
    return /^(STATS|DASHBOARD|STARTING)$/.test(s) ? 'amb' : 'mut';
  }

  function badge(text, tone, tip) { return el('span', { class: 'badge ' + (tone || 'mut'), text, 'data-tip': tip }); }
  function btn(text, cls, tip, onClick) { return el('button', { type: 'button', class: 'btn sm' + (cls ? ' ' + cls : ''), text, 'data-tip': tip, onClick }); }
  function td(val, cls) { return typeof val === 'object' && val !== null ? el('td', cls ? { class: cls } : null, val) : el('td', { class: cls, text: val }); }

  function updateSummary(proxyCount) {
    const pill = $('ops-summary-pill');
    if (!pill) return;
    const n = state.backups.length;
    const parts = [n + (n === 1 ? ' backup' : ' backups')];
    if (typeof proxyCount === 'number') parts.push(proxyCount + (proxyCount === 1 ? ' proxy' : ' proxies'));
    pill.textContent = parts.join(' · ');
  }

  function envLabel(e) {
    return (e.running ? '[UP] ' : '') + e.id + ' — ' + e.engine + ' ' + e.version + ' (' + e.category + ')';
  }

  function populateRunningEnvs(sel, preferred) {
    if (!sel) return 0;
    const prev = preferred || sel.value || (mdb().status && mdb().status.env) || '';
    clear(sel);
    const running = state.availableEnvs.filter((e) => e.running);
    if (!running.length) {
      sel.appendChild(el('option', { value: '', text: 'No running environments', disabled: true }));
      sel.value = '';
      return 0;
    }
    running.forEach((e) => sel.appendChild(el('option', { value: e.id, text: envLabel(e) })));
    sel.value = running.some((e) => e.id === prev) ? prev : running[0].id;
    return running.length;
  }

  // --- Sub-tab 1: Backup & Restore ---

  async function loadBackups() {
    setError('');
    try {
      const [bk, acc] = await Promise.all([api('/api/ops/backups'), api('/api/ops/access').catch(() => null)]);
      if (acc && Array.isArray(acc.available_envs)) state.availableEnvs = acc.available_envs;
      state.backups = Array.isArray(bk.backups) ? bk.backups : [];
      state.jobs = Array.isArray(bk.jobs) ? bk.jobs : [];
      $('ops-bk-create').disabled = populateRunningEnvs($('ops-bk-env')) === 0;
      renderBackups();
      renderJobs();
      updateSummary();
      const active = state.jobs.find((j) => j.status === 'running');
      if (active && state.activeJobId !== active.id) { showJobBanner(active); startJobPoll(active.id); }
    } catch (err) { setError('Failed to load backups: ' + err.message); }
  }

  function renderBackups() {
    const tbody = $('ops-bk-tbody');
    clear(tbody);
    const total = state.backups.reduce((sum, b) => sum + (Number(b.size_bytes) || 0), 0);
    $('ops-bk-count').textContent = state.backups.length + (state.backups.length === 1 ? ' file' : ' files');
    $('ops-bk-total').textContent = fmtBytes(total);
    $('ops-bk-empty').hidden = state.backups.length > 0;
    $('ops-bk-table-wrap').hidden = state.backups.length === 0;

    state.backups.forEach((b) => {
      const acts = el('div', { class: 'ops-actions' },
        btn('Restore', '', 'Restore archive to running primary', () => openConfirm('restore', b)),
        btn('Delete', 'ops-danger', 'Delete archive from ./backups/', () => openConfirm('delete', b))
      );
      tbody.appendChild(el('tr', null,
        td(b.filename, 'ops-mono'), td(badge(b.env || 'unknown', 'cyan')), td(badge(b.engine || '-', 'mut')),
        td(fmtBytes(b.size_bytes), 'ops-ar ops-num'), td(fmtTime(b.modified_at), 'ops-mono'), td(acts, 'ops-ar')
      ));
    });
  }

  function renderJobs() {
    const tbody = $('ops-jobs-tbody');
    clear(tbody);
    $('ops-jobs-count').textContent = String(state.jobs.length);
    $('ops-jobs-card').hidden = state.jobs.length === 0;

    state.jobs.slice(0, 12).forEach((j) => {
      tbody.appendChild(el('tr', null,
        td(j.id, 'ops-mono'), td(j.kind || '-'), td(j.env || '-'), td(j.filename || '-', 'ops-mono'),
        td(badge(String(j.status || '').toUpperCase(), badgeTone(j.status))),
        td(j.status === 'running' ? '...' : String(j.exit_code), 'ops-ar ops-num'),
        td(btn('Inspect', '', 'Show job command logs', () => showJobBanner(j)), 'ops-ar')
      ));
    });
  }

  function showJobBanner(job) {
    state.activeJobId = job.id || '';
    $('ops-job-banner').hidden = false;
    const st = String(job.status || 'running').toUpperCase();
    const bEl = $('ops-job-status');
    bEl.textContent = st;
    bEl.className = 'badge ' + (st === 'RUNNING' ? 'cyan' : badgeTone(st));
    $('ops-job-title').textContent = (job.kind === 'restore' ? 'Restore' : 'Backup') + ' · ' + (job.env || '-') + (job.filename ? ' → ' + job.filename : '');
    $('ops-job-exit').textContent = [
      job.container ? 'ctr:' + job.container : '',
      job.status !== 'running' ? 'exit:' + job.exit_code : '',
      job.size_bytes > 0 ? fmtBytes(job.size_bytes) : '',
    ].filter(Boolean).join(' · ');

    const lines = Array.isArray(job.logs) ? job.logs.slice() : [];
    if (job.error) lines.push('ERROR: ' + job.error);
    const logEl = $('ops-job-log');
    logEl.textContent = lines.length ? lines.join('\n') : 'Waiting for output...';
    logEl.scrollTop = logEl.scrollHeight;
  }

  function stopJobPoll() {
    if (state.jobTimer) { clearInterval(state.jobTimer); state.jobTimer = null; }
  }

  function startJobPoll(jobId) {
    stopJobPoll();
    state.jobTimer = setInterval(async () => {
      try {
        const job = await api('/api/ops/jobs/' + encodeURIComponent(jobId));
        showJobBanner(job);
        if (job.status !== 'running') {
          stopJobPoll();
          const ok = job.status === 'succeeded';
          toast((job.kind === 'restore' ? 'Restore ' : 'Backup ') + (ok ? 'succeeded' : 'failed'), ok ? 'ok' : 'err');
          loadBackups();
        }
      } catch (err) { stopJobPoll(); setError('Job poll failed: ' + err.message); }
    }, 1200);
  }

  async function createBackup() {
    const env = $('ops-bk-env').value;
    if (!env) { toast('Start an environment first', 'err'); return; }
    const trigger = $('ops-bk-create');
    trigger.disabled = true;
    setError('');
    try {
      const job = await api('/api/ops/backups/create', { method: 'POST', body: { env, database: $('ops-bk-db').value.trim() } });
      showJobBanner(job);
      toast('Backup started for ' + env, 'info');
      startJobPoll(job.id);
    } catch (err) { setError('Backup failed: ' + err.message); toast(err.message, 'err'); }
    finally { trigger.disabled = false; }
  }

  function openConfirm(mode, backup) {
    state.confirm = { mode, backup };
    const isRes = mode === 'restore';
    $('ops-confirm-kicker').textContent = isRes ? 'RESTORE CONFIRMATION' : 'DELETE CONFIRMATION';
    $('ops-confirm-title').textContent = (isRes ? 'Restore ' : 'Delete ') + backup.filename;
    $('ops-confirm-msg').textContent = isRes
      ? 'Apply archive to target primary. Existing objects may be overwritten.'
      : 'Permanently delete this archive from ./backups/.';
    $('ops-confirm-env-wrap').hidden = !isRes;
    $('ops-confirm-db-wrap').hidden = !isRes;
    const okBtn = $('ops-confirm-ok');
    okBtn.textContent = isRes ? 'Confirm Restore' : 'Confirm Delete';
    $('ops-confirm-db').value = '';
    okBtn.disabled = isRes && populateRunningEnvs($('ops-confirm-env'), backup.env) === 0;
    const box = $('ops-confirm-box');
    box.hidden = false;
    box.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }

  function closeConfirm() { state.confirm = null; $('ops-confirm-box').hidden = true; }

  async function executeConfirm() {
    if (!state.confirm) return;
    const { mode, backup } = state.confirm;
    const okBtn = $('ops-confirm-ok');
    okBtn.disabled = true;
    setError('');
    try {
      if (mode === 'restore') {
        const env = $('ops-confirm-env').value;
        if (!env) throw new Error('Select a running target environment');
        const body = { env, filename: backup.filename, database: $('ops-confirm-db').value.trim(), confirm: true };
        const job = await api('/api/ops/backups/restore', { method: 'POST', body });
        closeConfirm();
        showJobBanner(job);
        toast('Restore started on ' + env, 'info');
        startJobPoll(job.id);
      } else {
        await api('/api/ops/backups/delete', { method: 'POST', body: { filename: backup.filename, confirm: true } });
        closeConfirm();
        toast('Deleted ' + backup.filename, 'ok');
        loadBackups();
      }
    } catch (err) { setError('Operation failed: ' + err.message); toast(err.message, 'err'); okBtn.disabled = false; }
  }

  // Sub-tabs 2 (Client Access) and 3 (Proxies Inspector) hooks.
  async function loadAccess() {}
  async function loadProxies() {}
  function syncProxyAutoRefresh() {}

  // --- Sub-tab Switching & Lifecycle Wiring ---

  function refreshActive() {
    if (state.subTab === 'backups') loadBackups();
    else if (state.subTab === 'access') loadAccess();
    else if (state.subTab === 'proxies') loadProxies();
  }

  function setSubTab(name) {
    state.subTab = name;
    root.querySelectorAll('.ops-tab').forEach((b) => {
      const on = b.getAttribute('data-ops-tab') === name;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    root.querySelectorAll('.ops-pane').forEach((p) => { p.hidden = p.getAttribute('data-ops-pane') !== name; });
    syncProxyAutoRefresh();
    if (state.viewActive) refreshActive();
  }

  root.querySelectorAll('.ops-tab').forEach((b) => b.addEventListener('click', () => setSubTab(b.getAttribute('data-ops-tab'))));
  $('ops-btn-refresh').addEventListener('click', refreshActive);
  $('ops-bk-create').addEventListener('click', createBackup);
  $('ops-job-close').addEventListener('click', () => { stopJobPoll(); $('ops-job-banner').hidden = true; });
  $('ops-confirm-cancel').addEventListener('click', closeConfirm);
  $('ops-confirm-ok').addEventListener('click', executeConfirm);

  function enterOps() { state.viewActive = true; syncProxyAutoRefresh(); refreshActive(); }

  window.addEventListener('mdb:view', (e) => {
    if (e.detail && e.detail.view === 'ops') enterOps();
    else { state.viewActive = false; syncProxyAutoRefresh(); }
  });
  window.addEventListener('mdb:status', (e) => {
    const env = e.detail && e.detail.status && e.detail.status.env;
    if (env && !state.selectedEnv) state.selectedEnv = env;
    if (state.viewActive && state.subTab === 'backups') loadBackups();
  });
  window.addEventListener('beforeunload', () => stopJobPoll());

  const viewSection = document.getElementById('view-ops');
  if (viewSection && !viewSection.hidden) enterOps();
})();

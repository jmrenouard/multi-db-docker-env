// Operations & Proxies UI controller: Backup/Restore, Client Access, Proxies Inspector.
(function () {
  'use strict';

  const root = document.getElementById('ops-root');
  if (!root) return;

  const $ = (id) => document.getElementById(id);
  const mdb = () => window.MDB || {};
  const common = () => window.MDBCommon || {};
  const isFr = () => mdb().lang === 'fr';
  const RAW_URL_RE = /^\/api\/ops\/proxies\/[a-zA-Z0-9._-]+\/raw$/;
  const ACCESS_HINT_FR = {
    pw: 'Les commandes référencent $DB_ROOT_PASSWORD depuis .env. Configurez des identifiants robustes avant toute mise en production.',
    wsl: 'Sous Windows WSL2 en réseau miroir, si le TCP direct 127.0.0.1 expire, utilisez docker exec ou appliquez le correctif iptables loopback0 WSL2.',
  };

  const FR = {
    kick: 'OPÉRATIONS // INFRASTRUCTURE', title: 'Opérations & Proxies', ready: 'Prêt', ref: 'Actualiser',
    h_root: 'Gérez sauvegardes/restaurations, commandes client et télémétrie HAProxy, Traefik et PgPool-II.',
    t_bk: 'Sauvegarde & Restauration', t_acc: 'Accès Client', t_prx: 'Inspecteur Proxies',
    bk_t: 'Sauvegarde & Restauration logique',
    h_bk: 'Exécute des dumps natifs (mysqldump, pg_dump, mongodump, ysql_dump) dans ./backups/. La restauration écrase les objets cibles.',
    env: 'Environnement', load: 'Chargement...', db_o: 'Base (optionnel)', ph_db: 'Toutes les bases (ou une base)',
    mk_bk: 'Créer sauvegarde', dism: 'Fermer', t_env: 'Environnement cible', t_db: 'Base cible (optionnel)',
    ph_def: 'Par défaut', can: 'Annuler', bk_inv: 'Inventaire sauvegardes', c_fn: 'Fichier', c_eng: 'Moteur',
    c_sz: 'Taille', c_ts: 'Horodatage',
    bk_emp: 'Aucune sauvegarde dans ./backups/. Choisissez un environnement actif et cliquez Créer sauvegarde.',
    jobs: 'Tâches récentes', c_job: 'Tâche', c_knd: 'Type', c_st: 'Statut', c_ex: 'Code',
    acc_t: 'Accès Client Standard — Proxies & Pods',
    h_acc: 'Connectez-vous via proxies (RW/RO) ou aux pods. Commandes avec $DB_ROOT_PASSWORD (.env), TLS CA et docker exec WSL2.',
    cat_s: 'Solution du catalogue (32 env.)', chk: 'Vérification', rel: 'Recharger',
    prx_e: 'Points d\'accès Proxy', prx_no: 'Aucun point d\'accès proxy configuré.',
    pod_e: 'Points d\'accès Pod / Nœud', pod_no: 'Aucun point d\'accès pod détecté.',
    prx_t: 'Inspecteur Temps Réel Proxies',
    h_prx: 'Surveille frontends, backends, routeurs et nœuds HAProxy, Traefik et PgPool-II via /api/ops/proxies/<ctr>/raw.',
    prx_l: 'Proxies :', upd_l: 'Mis à jour :', auto: 'Auto-actualisation (5s)', ref_p: 'Actualiser proxies',
    nat: 'STATS NATIVES', op_t: 'Nouvel onglet', cls: 'Fermer',
    prx_emp: 'Aucun conteneur proxy actif (haproxy*, traefik*, pgpool*) détecté.',
  };
  const DYN_FR = {
    Restore: 'Restaurer', Delete: 'Supprimer', Copy: 'Copier', Inspect: 'Inspecter',
    'Open SQL Tab': 'Ouvrir onglet SQL', 'Preview Inline': 'Aperçu intégré', 'Native Stats': 'Stats natives',
    RUNNING: 'ACTIF', UP: 'ACTIF', STOPPED: 'ARRÊTÉ', DOWN: 'ARRÊTÉ',
    'STOPPED (DEFAULTS)': 'ARRÊTÉ (DÉFAUT)', SUCCEEDED: 'RÉUSSI', FAILED: 'ÉCHOUÉ', OPEN: 'OUVERT',
    Server: 'Serveur', Status: 'Statut', Check: 'Contrôle', Cur: 'Act.', In: 'Entrée', Out: 'Sortie', Downtime: 'Indispo',
    'No running environments': 'Aucun environnement actif',
    'Running Environments': 'Environnements actifs', 'Catalog Solutions (Stopped)': 'Solutions (Arrêtées)',
    'Direct Client CLI': 'CLI Client Direct', 'Standard Client CLI': 'CLI Client Standard',
    'docker exec (WSL2 Fallback)': 'docker exec (Secours WSL2)',
    'Waiting for output...': 'En attente de sortie...',
    'No HAProxy stat rows available.': 'Aucune statistique HAProxy disponible.',
    'RESTORE CONFIRMATION': 'CONFIRMATION RESTAURATION', 'DELETE CONFIRMATION': 'CONFIRMATION SUPPRESSION',
    'Confirm Restore': 'Confirmer restauration', 'Confirm Delete': 'Confirmer suppression',
    'Apply archive to target primary. Existing objects may be overwritten.': 'Appliquer l\'archive sur le primaire cible. Les objets existants peuvent être écrasés.',
    'Permanently delete this archive from ./backups/.': 'Supprimer définitivement cette archive de ./backups/.',
  };
  const trDyn = (s) => {
    if (!isFr()) return s;
    if (DYN_FR[s]) return DYN_FR[s];
    const u = String(s || '');
    return u.startsWith('UP ') ? 'ACTIF ' + u.slice(3) : (u.startsWith('DOWN ') ? 'ARRÊTÉ ' + u.slice(5) : s);
  };

  const state = {
    viewActive: false,
    subTab: 'backups',
    availableEnvs: [],
    backups: [],
    jobs: [],
    selectedEnv: '',
    accessSeq: 0,
    activeJobId: '',
    jobTimer: null,
    proxyTimer: null,
    proxyBusy: false,
    confirm: null,
    rawPreview: null,
    hasSummary: false,
    lastProxyCount: undefined,
    lastJob: null,
    lastProxies: null,
    lastAccessData: null,
  };

  // Build DOM nodes strictly via textContent (zero raw HTML parsing).
  function el(tag, attrs, ...kids) {
    const node = document.createElement(tag);
    if (attrs) {
      const safeTr = !/^(pre|code)$/i.test(tag) && !(attrs.class && /ops-mono|ops-cmd-code|ops-ep-name/.test(attrs.class));
      for (const [k, v] of Object.entries(attrs)) {
        if (v == null || v === false) continue;
        if (k === 'class') node.className = v;
        else if (k === 'text') node.textContent = String(safeTr ? trDyn(v) : v);
        else if (k === 'onClick') node.addEventListener('click', v);
        else if (k === 'disabled') node.disabled = Boolean(v);
        else node.setAttribute(k, String(k === 'label' ? trDyn(v) : v));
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
    if (typeof common().fmtBytes === 'function') return common().fmtBytes(n);
    const x = Number(n);
    return Number.isFinite(x) && x > 0 ? x.toFixed(0) + ' B' : '0 B';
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
  function td(val, cls, tip) { return typeof val === 'object' && val !== null ? el('td', { class: cls, 'data-tip': tip }, val) : el('td', { class: cls, 'data-tip': tip, text: val }); }

  function proxyTypeTip(pt) {
    const s = String(pt || '').toLowerCase();
    if (s === 'haproxy') return 'HAProxy TCP/HTTP load balancer routing RW/RO database traffic with health checks';
    if (s === 'traefik') return 'Traefik reverse proxy exposing standalone database containers on shared single ports';
    if (s === 'pgpool') return 'PgPool-II PostgreSQL connection pooler and read/write query splitter';
    return 'Database network proxy container';
  }
  function roleTip(role) {
    const s = String(role || '').toUpperCase();
    if (s === 'RW' || s === 'PRIMARY') return 'Read-Write endpoint routing transactions to writable PRIMARY node(s)';
    if (s === 'RO' || s === 'SECONDARY' || s === 'STANDBY') return 'Read-Only endpoint balancing read queries across healthy secondary/standby nodes';
    if (s === 'STATS' || s === 'DASHBOARD') return 'Administrative HTTP statistics or routing dashboard listener';
    return 'Endpoint routing role: ' + role;
  }
  function hapStateTip(status) {
    if (typeof mdb().hapStateTip === 'function') return mdb().hapStateTip(status);
    const s = String(status || '').toUpperCase();
    if (s === 'OPEN') return 'OPEN: frontend listener is accepting incoming client connections';
    if (s.startsWith('UP')) return 'UP: backend server passed health checks and receives frontend traffic';
    if (s.startsWith('DOWN')) return 'DOWN: backend server failed health checks and is excluded from traffic';
    return 'Current HAProxy operational state';
  }
  function hapCheckTip(code) {
    if (typeof mdb().hapCheckTip === 'function') return mdb().hapCheckTip(code);
    const c = String(code || '').toUpperCase();
    if (c === 'L7OK') return 'L7OK: Layer-7 HTTP health check returned HTTP 200 (ONLINE & eligible)';
    if (c === 'L7STS') return 'L7STS: Layer-7 HTTP health check returned HTTP 503 (excluded: GR OFFLINE, RO, or wrong role)';
    if (c === 'L4OK') return 'L4OK: Layer-4 TCP port check succeeded';
    if (c === 'L4CON') return 'L4CON: TCP connection refused by health check endpoint or backend';
    if (c === 'L4TOUT' || c === 'L7TOUT') return c + ': health check timed out';
    return 'Last HAProxy health check status code';
  }

  function updateSummary(proxyCount) {
    state.hasSummary = true;
    if (typeof proxyCount === 'number') state.lastProxyCount = proxyCount;
    const pill = $('ops-summary-pill');
    if (!pill) return;
    const n = state.backups.length;
    const parts = [n + (isFr() ? (n === 1 ? ' sauvegarde' : ' sauvegardes') : (n === 1 ? ' backup' : ' backups'))];
    if (typeof state.lastProxyCount === 'number') parts.push(state.lastProxyCount + (state.lastProxyCount === 1 ? ' proxy' : ' proxies'));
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
    const n = state.backups.length;
    $('ops-bk-count').textContent = n + (isFr() ? (n === 1 ? ' fichier' : ' fichiers') : (n === 1 ? ' file' : ' files'));
    $('ops-bk-total').textContent = fmtBytes(total);
    $('ops-bk-empty').hidden = state.backups.length > 0;
    $('ops-bk-table-wrap').hidden = state.backups.length === 0;

    state.backups.forEach((b) => {
      const acts = el('div', { class: 'ops-actions' },
        btn('Restore', '', 'Restore archive to running primary', () => openConfirm('restore', b)),
        btn('Delete', 'ops-danger', 'Delete archive from ./backups/', () => openConfirm('delete', b))
      );
      tbody.appendChild(el('tr', null,
        td(b.filename, 'ops-mono'), td(badge(b.env || 'unknown', 'cyan', 'Source environment of this backup')), td(badge(b.engine || '-', 'mut', 'Database dump engine format')),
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
        td(badge(String(j.status || '').toUpperCase(), badgeTone(j.status), 'Asynchronous backup/restore job state')),
        td(j.status === 'running' ? '...' : String(j.exit_code), 'ops-ar ops-num'),
        td(btn('Inspect', '', 'Show job command logs', () => showJobBanner(j)), 'ops-ar')
      ));
    });
  }

  function showJobBanner(job) {
    state.lastJob = job;
    state.activeJobId = job.id || '';
    $('ops-job-banner').hidden = false;
    const st = String(job.status || 'running').toUpperCase();
    const bEl = $('ops-job-status');
    bEl.textContent = trDyn(st);
    bEl.className = 'badge ' + (st === 'RUNNING' ? 'cyan' : badgeTone(st));
    const kind = job.kind === 'restore' ? (isFr() ? 'Restauration' : 'Restore') : (isFr() ? 'Sauvegarde' : 'Backup');
    $('ops-job-title').textContent = kind + ' · ' + (job.env || '-') + (job.filename ? ' → ' + job.filename : '');
    $('ops-job-exit').textContent = [
      job.container ? 'ctr:' + job.container : '',
      job.status !== 'running' ? 'exit:' + job.exit_code : '',
      job.size_bytes > 0 ? fmtBytes(job.size_bytes) : '',
    ].filter(Boolean).join(' · ');

    const lines = Array.isArray(job.logs) ? job.logs.slice() : [];
    if (job.error) lines.push('ERROR: ' + job.error);
    const logEl = $('ops-job-log');
    logEl.textContent = lines.length ? lines.join('\n') : trDyn('Waiting for output...');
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
      if (job.status === 'running') { toast('Backup started for ' + env, 'info'); startJobPoll(job.id); }
      else { toast('Backup ' + job.status + ': ' + (job.filename || env), job.status === 'succeeded' ? 'ok' : 'err'); loadBackups(); }
    } catch (err) { setError('Backup failed: ' + err.message); toast(err.message, 'err'); }
    finally { trigger.disabled = false; }
  }

  function openConfirm(mode, backup) {
    state.confirm = { mode, backup };
    const isRes = mode === 'restore';
    $('ops-confirm-kicker').textContent = trDyn(isRes ? 'RESTORE CONFIRMATION' : 'DELETE CONFIRMATION');
    $('ops-confirm-title').textContent = trDyn(isRes ? 'Restore' : 'Delete') + ' ' + backup.filename;
    $('ops-confirm-msg').textContent = trDyn(isRes
      ? 'Apply archive to target primary. Existing objects may be overwritten.'
      : 'Permanently delete this archive from ./backups/.');
    $('ops-confirm-env-wrap').hidden = !isRes;
    $('ops-confirm-db-wrap').hidden = !isRes;
    const okBtn = $('ops-confirm-ok');
    okBtn.textContent = trDyn(isRes ? 'Confirm Restore' : 'Confirm Delete');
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
        if (job.status === 'running') { toast('Restore started on ' + env, 'info'); startJobPoll(job.id); }
        else { toast('Restore ' + job.status + ' on ' + env, job.status === 'succeeded' ? 'ok' : 'err'); loadBackups(); }
      } else {
        await api('/api/ops/backups/delete', { method: 'POST', body: { filename: backup.filename, confirm: true } });
        closeConfirm();
        toast('Deleted ' + backup.filename, 'ok');
        loadBackups();
      }
    } catch (err) { setError('Operation failed: ' + err.message); toast(err.message, 'err'); okBtn.disabled = false; }
  }

  // --- Sub-tab 2: Standard Client Access (Proxy & Pods) ---

  async function copyText(text, label) {
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(text);
      } else {
        const ta = el('textarea', { text });
        ta.style.cssText = 'position:fixed;opacity:0';
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        document.body.removeChild(ta);
      }
      toast('Copied ' + label, 'ok');
    } catch (err) { toast('Copy failed: ' + err.message, 'err'); }
  }

  // Jump directly to a node's SQL tab in Workbench (active GR env) or Solutions workspace.
  function openNodeSQLTab(env, container, targetId) {
    const apiMDB = mdb();
    const st = apiMDB.status;
    const tgt = targetId || container;
    if (st && st.env === env && typeof apiMDB.openSqlTab === 'function') {
      const list = Array.isArray(st.targets) ? st.targets : [];
      const hit = list.find((t) => t.id === tgt || t.container === container);
      apiMDB.openSqlTab(hit ? hit.id : tgt);
      toast('Opened SQL tab for ' + (hit ? hit.id : tgt), 'info');
      return;
    }
    if (typeof apiMDB.showView === 'function') apiMDB.showView('catalog');
    window.dispatchEvent(new CustomEvent('mdb:open-sql', {
      detail: { env, container, target: tgt },
    }));
    toast('Opening SQL console for ' + env + ' / ' + container, 'info');
  }

  function populateCatalogEnvs(selected) {
    const sel = $('ops-acc-env');
    if (!sel) return;
    clear(sel);
    const running = state.availableEnvs.filter((e) => e.running);
    const stopped = state.availableEnvs.filter((e) => !e.running);
    [['Running Environments', running], ['Catalog Solutions (Stopped)', stopped]].forEach(([lbl, items]) => {
      if (!items.length) return;
      const grp = el('optgroup', { label: lbl });
      items.forEach((e) => grp.appendChild(el('option', { value: e.id, text: envLabel(e) })));
      sel.appendChild(grp);
    });
    if (selected && state.availableEnvs.some((e) => e.id === selected)) sel.value = selected;
    else if (running.length) sel.value = running[0].id;
    else if (state.availableEnvs.length) sel.value = state.availableEnvs[0].id;
  }

  function buildCmdRow(label, cmd, tip) {
    if (!cmd) return null;
    return el('div', { class: 'ops-cmd-row' },
      el('div', { class: 'ops-between' },
        el('span', { class: 'ops-label', text: label }),
        btn('Copy', '', tip, () => copyText(cmd, label))
      ),
      el('pre', { class: 'ops-cmd-code', text: cmd })
    );
  }

  function findProxyWorkbenchTarget(env, ep) {
    const st = mdb().status;
    if (!st || st.env !== env || !Array.isArray(st.targets)) return '';
    const role = String(ep.role || '').toUpperCase();
    const guess = role === 'RW' ? 'haproxy_rw' : (role === 'RO' ? 'haproxy_ro' : '');
    const hit = st.targets.find((t) => t.id === guess || (guess && t.id === ep.name));
    return hit ? hit.id : '';
  }

  function renderEndpointCard(ep, env, isPod) {
    const tags = [];
    if (!isPod && ep.proxy_type) tags.push(badge(String(ep.proxy_type).toUpperCase(), badgeTone(ep.proxy_type), proxyTypeTip(ep.proxy_type)));
    if (ep.role) tags.push(badge(ep.role, badgeTone(ep.role), roleTip(ep.role)));
    if (ep.tls_required || ep.ca_cert) {
      tags.push(badge('TLS', 'amb', ep.ca_cert ? 'TLS enabled — CA cert: ' + ep.ca_cert : 'TLS encryption enabled'));
    }
    if (isPod && ep.container) {
      tags.push(btn('Open SQL Tab', 'pri', 'Open ' + ep.container + ' in the SQL query console', () => openNodeSQLTab(env, ep.container)));
    } else if (!isPod) {
      const wbTarget = findProxyWorkbenchTarget(env, ep);
      if (wbTarget) tags.push(btn('Open SQL Tab', 'pri', 'Open ' + wbTarget + ' in Workbench', () => openNodeSQLTab(env, ep.container, wbTarget)));
    }

    const host = (ep.host || '127.0.0.1') + ':' + (ep.host_port || '-') + (ep.internal_port ? ' → :' + ep.internal_port : '');
    const subParts = [host];
    if (!isPod && ep.container) subParts.push(ep.container);
    if (isPod && ep.service && ep.service !== ep.container) subParts.push('svc:' + ep.service);
    if (ep.ca_cert) subParts.push('CA: ' + ep.ca_cert);

    return el('article', { class: 'ops-ep-card' },
      el('div', { class: 'ops-between' },
        el('div', { class: 'ops-group' },
          el('span', { class: 'ops-dot ' + (ep.running ? 'up' : 'down'), 'data-tip': ep.running ? 'Container is running and reachable on mapped port' : 'Container is stopped (displaying default catalog port)' }),
          el('span', { class: 'ops-ep-name', text: isPod ? (ep.container || ep.service || 'Node') : (ep.name || ep.container || 'Proxy') })
        ),
        el('div', { class: 'ops-group' }, tags)
      ),
      el('div', { class: 'ops-mono', 'data-tip': 'Host loopback address and port mapped to container internal port', text: subParts.join(' · ') }),
      buildCmdRow(isPod ? 'Direct Client CLI' : 'Standard Client CLI', ep.cli_cmd, 'Copy standard client CLI command'),
      buildCmdRow('DSN / URI', ep.dsn_uri, 'Copy connection DSN or URI'),
      buildCmdRow('docker exec (WSL2 Fallback)', ep.docker_exec_cmd, 'Copy docker exec fallback command')
    );
  }

  function renderAccessHint(data) {
    const elHint = $('ops-acc-hint');
    if (!elHint) return;
    if (!data) {
      elHint.textContent = '';
      elHint.hidden = true;
      return;
    }
    const hints = isFr()
      ? [
          data.password_hint_fr || (data.password_hint ? ACCESS_HINT_FR.pw : ''),
          data.wsl_hint_fr || (data.wsl_hint ? ACCESS_HINT_FR.wsl : ''),
        ].filter(Boolean)
      : [data.password_hint, data.wsl_hint].filter(Boolean);
    elHint.textContent = hints.join(' — ');
    elHint.hidden = hints.length === 0;
  }

  async function loadAccess(envId) {
    setError('');
    const seq = ++state.accessSeq;
    const target = envId !== undefined ? envId : state.selectedEnv;
    const url = target ? '/api/ops/access?env=' + encodeURIComponent(target) : '/api/ops/access';
    try {
      const data = await api(url);
      if (seq !== state.accessSeq) return;
      state.lastAccessData = data;
      if (Array.isArray(data.available_envs)) state.availableEnvs = data.available_envs;
      state.selectedEnv = data.env || target || '';
      populateCatalogEnvs(state.selectedEnv);

      const stBadge = $('ops-acc-state');
      stBadge.textContent = trDyn(data.running ? 'RUNNING' : 'STOPPED (DEFAULTS)');
      stBadge.className = 'badge ' + (data.running ? 'grn' : 'mut');

      const metaText = [data.engine, data.version].filter(Boolean).join(' ');
      $('ops-acc-meta').textContent = metaText;
      $('ops-acc-meta').hidden = !metaText;

      renderAccessHint(data);

      const proxies = Array.isArray(data.proxy_endpoints) ? data.proxy_endpoints : [];
      const proxyBox = $('ops-acc-proxies');
      clear(proxyBox);
      $('ops-acc-proxy-count').textContent = String(proxies.length);
      $('ops-acc-proxies-empty').hidden = proxies.length > 0;
      proxies.forEach((ep) => proxyBox.appendChild(renderEndpointCard(ep, data.env, false)));

      const pods = Array.isArray(data.pod_endpoints) ? data.pod_endpoints : [];
      const podBox = $('ops-acc-pods');
      clear(podBox);
      $('ops-acc-pod-count').textContent = String(pods.length);
      $('ops-acc-pods-empty').hidden = pods.length > 0;
      pods.forEach((pod) => podBox.appendChild(renderEndpointCard(pod, data.env, true)));
    } catch (err) {
      if (seq === state.accessSeq) setError('Failed to load client access: ' + err.message);
    }
  }

  // --- Sub-tab 3: All-Proxies Live Inspector ---

  function fmtDur(sec) {
    if (typeof common().fmtDur === 'function') return common().fmtDur(sec);
    const s = Number(sec);
    return Number.isFinite(s) && s > 0 ? s + 's' : '0s';
  }

  function isSafeRawURL(url) {
    return typeof url === 'string' && RAW_URL_RE.test(url);
  }

  function renderHAProxyTable(frontends, backends) {
    const rows = []
      .concat((frontends || []).map((r) => Object.assign({ _g: 'FE' }, r)))
      .concat((backends || []).map((r) => Object.assign({ _g: 'BE' }, r)));
    if (!rows.length) return el('div', { class: 'ops-empty', text: 'No HAProxy stat rows available.' });

    const headers = [
      ['Type', '', 'FE = client-facing frontend listener; BE = backend target server'],
      ['Pool', '', 'HAProxy frontend or backend pool name (e.g. mysql_rw, mysql_primary, mysql_secondaries)'],
      ['Server', '', 'FRONTEND listener or target backend server name'],
      ['Status', '', 'HAProxy state: OPEN (listener active), UP (routing traffic), DOWN (excluded by health check)'],
      ['Check', '', 'Last health check code: L7OK (HTTP 200 OK), L7STS (HTTP 503 excluded), L4OK (TCP open)'],
      ['Cur', 'ops-ar', 'Current active concurrent sessions'],
      ['Max', 'ops-ar', 'Peak concurrent sessions recorded since HAProxy start'],
      ['Total', 'ops-ar', 'Total cumulative sessions handled'],
      ['In', 'ops-ar', 'Cumulative bytes received'],
      ['Out', 'ops-ar', 'Cumulative bytes transmitted'],
      ['Downtime', 'ops-ar', 'Cumulative seconds this backend server spent marked DOWN'],
    ];
    const thead = el('thead', null, el('tr', null, headers.map(([h, c, tip]) => el('th', { class: c, 'data-tip': tip, text: h }))));
    const tbody = el('tbody', null, rows.map((r) => el('tr', null,
      td(badge(r._g, r._g === 'FE' ? 'cyan' : 'mut', r._g === 'FE' ? 'Frontend listener accepting client connections' : 'Backend server receiving routed traffic')),
      td(r.pxname || '-', 'ops-mono'),
      td(r.svname || '-', 'ops-mono'),
      td(badge(r.status || '-', badgeTone(r.status), hapStateTip(r.status))),
      td(r.check_status || '-', 'ops-mono', r.check_status ? hapCheckTip(r.check_status) : 'No active health check probe for frontend listeners'),
      td(String(r.scur ?? 0), 'ops-ar'),
      td(String(r.smax ?? 0), 'ops-ar'),
      td(String(r.stot ?? 0), 'ops-ar'),
      td(fmtBytes(r.bin), 'ops-ar'),
      td(fmtBytes(r.bout), 'ops-ar'),
      td(fmtDur(r.downtime), 'ops-ar')
    )));
    return el('div', { class: 'tbox' }, el('table', { class: 'tbl ops-tbl' }, thead, tbody));
  }

  function renderObjTable(items, emptyText) {
    if (!Array.isArray(items) || !items.length) return el('div', { class: 'ops-empty', text: emptyText });
    const first = items[0];
    if (typeof first !== 'object' || first === null) {
      return el('pre', { class: 'ops-console', text: items.map(String).join('\n') });
    }
    const cols = Object.keys(first);
    const thead = el('thead', null, el('tr', null, cols.map((c) => el('th', { text: c }))));
    const tbody = el('tbody', null, items.map((row) => el('tr', null, cols.map((c) => {
      const val = row[c] == null ? '-' : String(row[c]);
      return (c === 'status' || c === 'role') ? td(badge(val, badgeTone(val))) : td(val, 'ops-mono');
    }))));
    return el('div', { class: 'tbox' }, el('table', { class: 'tbl ops-tbl' }, thead, tbody));
  }

  function renderTraefikBody(tk) {
    if (!tk || typeof tk !== 'object') return el('div', { class: 'ops-empty', text: 'No Traefik overview telemetry returned.' });
    const wrap = el('div', { class: 'ops-pane' });
    const pills = el('div', { class: 'ops-metrics' });
    ['http', 'tcp', 'udp'].forEach((proto) => {
      const sec = tk[proto] || (tk.overview && tk.overview[proto]);
      if (!sec || typeof sec !== 'object') return;
      const rTot = sec.routers && typeof sec.routers.total === 'number' ? sec.routers.total : null;
      const sTot = sec.services && typeof sec.services.total === 'number' ? sec.services.total : null;
      if (rTot !== null || sTot !== null) {
        pills.appendChild(badge(proto.toUpperCase() + ': ' + (rTot ?? 0) + ' routers · ' + (sTot ?? 0) + ' services', 'cyan', 'Active Traefik ' + proto.toUpperCase() + ' routers and backend services'));
      }
    });
    if (pills.childNodes.length) wrap.appendChild(pills);
    if (Array.isArray(tk.routers) && tk.routers.length) wrap.appendChild(renderObjTable(tk.routers, 'No Traefik routers.'));
    else if (Array.isArray(tk.tcp_routers) && tk.tcp_routers.length) wrap.appendChild(renderObjTable(tk.tcp_routers, 'No TCP routers.'));
    else if (!pills.childNodes.length) wrap.appendChild(el('pre', { class: 'ops-console', text: JSON.stringify(tk, null, 2) }));
    return wrap;
  }

  function renderPgPoolBody(pg) {
    if (!pg || typeof pg !== 'object') return el('div', { class: 'ops-empty', text: 'No PgPool-II telemetry returned.' });
    const wrap = el('div', { class: 'ops-pane' });
    wrap.appendChild(renderObjTable(pg.nodes, 'No PgPool-II pool_nodes rows returned.'));
    if (Array.isArray(pg.status) && pg.status.length) {
      const strip = el('div', { class: 'ops-metrics' });
      pg.status.slice(0, 8).forEach((s) => {
        const text = typeof s === 'object' && s ? (s.item || s.name || '') + '=' + (s.value ?? '') : String(s);
        strip.appendChild(badge(text, 'mut'));
      });
      wrap.appendChild(strip);
    }
    return wrap;
  }

  async function openRawPreview(proxy) {
    if (!isSafeRawURL(proxy.raw_stats_url)) return;
    state.rawPreview = proxy;
    const drawer = $('ops-raw-drawer');
    const frame = $('ops-raw-frame');
    const pre = $('ops-raw-pre');

    $('ops-raw-title').textContent = proxy.container + ' (' + String(proxy.proxy_type || '').toUpperCase() + ')';
    $('ops-raw-ext').setAttribute('href', proxy.raw_stats_url);
    drawer.hidden = false;

    if (proxy.proxy_type === 'haproxy') {
      pre.hidden = true;
      frame.hidden = false;
      frame.setAttribute('src', proxy.raw_stats_url + '?t=' + Date.now());
    } else {
      frame.hidden = true;
      frame.removeAttribute('src');
      pre.hidden = false;
      pre.textContent = 'Loading raw proxy telemetry...';
      try {
        const res = await fetch(proxy.raw_stats_url);
        if (!res.ok) throw new Error('HTTP ' + res.status);
        const text = await res.text();
        try { pre.textContent = JSON.stringify(JSON.parse(text), null, 2); }
        catch (_) { pre.textContent = text; }
      } catch (err) {
        pre.textContent = 'Failed to load raw telemetry: ' + err.message;
      }
    }
    drawer.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }

  function closeRawPreview() {
    state.rawPreview = null;
    $('ops-raw-drawer').hidden = true;
    const frame = $('ops-raw-frame');
    frame.setAttribute('src', 'about:blank');
    frame.removeAttribute('src');
  }

  function renderProxiesList(proxies) {
    state.lastProxies = proxies;
    const list = $('ops-prx-list');
    const frag = document.createDocumentFragment();
    proxies.forEach((p) => {
      const actions = [];
      if (isSafeRawURL(p.raw_stats_url)) {
        actions.push(el('a', {
          class: 'btn sm', href: p.raw_stats_url, target: '_blank', rel: 'noopener', text: 'Native Stats',
          'data-tip': 'Open native proxy stats in a new tab via backend bridge',
        }));
        actions.push(btn('Preview Inline', 'pri', 'Preview native proxy stats inside inspector drawer', () => openRawPreview(p)));
      }
      const isUp = /up/i.test(p.status || '');
      const header = el('div', { class: 'ops-between' },
        el('div', { class: 'ops-group' },
          el('span', { class: 'ops-dot ' + (isUp ? 'up' : 'down'), 'data-tip': isUp ? 'Proxy container is running' : 'Proxy container is not running' }),
          el('span', { class: 'ops-ep-name', text: p.container }),
          badge(String(p.proxy_type || 'proxy').toUpperCase(), badgeTone(p.proxy_type), proxyTypeTip(p.proxy_type)),
          p.env ? badge(p.env, 'mut', 'Associated catalog database environment') : null,
          p.source ? badge('via ' + p.source, 'mut', 'Backend telemetry transport used to fetch proxy stats') : null
        ),
        el('div', { class: 'ops-group' }, actions)
      );

      let body = null;
      if (p.proxy_type === 'traefik') body = (p.error && !p.traefik) ? null : renderTraefikBody(p.traefik);
      else if (p.proxy_type === 'pgpool') body = (p.error && !p.pgpool) ? null : renderPgPoolBody(p.pgpool);
      else body = (p.error && !(p.frontends && p.frontends.length) && !(p.backends && p.backends.length)) ? null : renderHAProxyTable(p.frontends, p.backends);

      frag.appendChild(el('article', { class: 'card' },
        header,
        el('div', { class: 'ops-mono', text: [p.status, p.image, p.ports].filter(Boolean).join(' · ') }),
        p.error ? el('div', { class: 'banner err', text: p.error }) : null,
        body
      ));
    });
    list.replaceChildren(frag);
  }

  async function loadProxies() {
    if (state.proxyBusy) return;
    state.proxyBusy = true;
    setError('');
    try {
      const data = await api('/api/ops/proxies');
      const proxies = Array.isArray(data.proxies) ? data.proxies : [];
      $('ops-prx-count').textContent = String(typeof data.count === 'number' ? data.count : proxies.length);
      $('ops-prx-updated').textContent = new Date().toTimeString().slice(0, 8);
      $('ops-prx-empty').hidden = proxies.length > 0;
      updateSummary(proxies.length);
      renderProxiesList(proxies);
    } catch (err) {
      setError('Failed to inspect proxies: ' + err.message);
    } finally {
      state.proxyBusy = false;
    }
  }

  function syncProxyAutoRefresh() {
    if (state.proxyTimer) { clearInterval(state.proxyTimer); state.proxyTimer = null; }
    const auto = $('ops-prx-auto');
    if (state.viewActive && state.subTab === 'proxies' && auto && auto.checked) {
      state.proxyTimer = setInterval(loadProxies, 5000);
    }
  }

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
  $('ops-acc-env').addEventListener('change', (e) => { state.selectedEnv = e.target.value; loadAccess(state.selectedEnv); });
  $('ops-acc-reload').addEventListener('click', () => loadAccess(state.selectedEnv));
  $('ops-prx-refresh').addEventListener('click', loadProxies);
  $('ops-prx-auto').addEventListener('change', syncProxyAutoRefresh);
  $('ops-raw-close').addEventListener('click', closeRawPreview);
  $('ops-raw-reload').addEventListener('click', () => { if (state.rawPreview) openRawPreview(state.rawPreview); });

  function applyLang() {
    const fr = isFr();
    if (typeof common().applyI18nAttrs === 'function') {
      common().applyI18nAttrs(root, 'data-oi18n', 'data-oi18n-ph', FR, fr);
    } else {
      root.querySelectorAll('[data-oi18n]').forEach((n) => {
        if (n.dataset.en === undefined) n.dataset.en = n.textContent;
        n.textContent = fr ? (FR[n.dataset.oi18n] || n.dataset.en) : n.dataset.en;
      });
      root.querySelectorAll('[data-oi18n-ph]').forEach((n) => {
        if (n.dataset.enPh === undefined) n.dataset.enPh = n.placeholder;
        n.placeholder = fr ? (FR[n.dataset.oi18nPh] || n.dataset.enPh) : n.dataset.enPh;
      });
    }
    if (state.hasSummary) updateSummary(state.lastProxyCount);
    if (state.availableEnvs.length) {
      populateRunningEnvs($('ops-bk-env'));
      if (!$('ops-confirm-env-wrap').hidden) populateRunningEnvs($('ops-confirm-env'));
    }
    renderBackups();
    renderJobs();
    if (state.lastJob && !$('ops-job-banner').hidden) showJobBanner(state.lastJob);
    if (state.confirm) openConfirm(state.confirm.mode, state.confirm.backup);
    if (state.lastAccessData) renderAccessHint(state.lastAccessData);
    if (state.viewActive && state.subTab === 'access') loadAccess();
    if (state.lastProxies) renderProxiesList(state.lastProxies);
  }

  function enterOps() { state.viewActive = true; syncProxyAutoRefresh(); refreshActive(); }

  window.addEventListener('mdb:lang', applyLang);

  window.addEventListener('mdb:view', (e) => {
    if (e.detail && e.detail.view === 'ops') enterOps();
    else { state.viewActive = false; syncProxyAutoRefresh(); }
  });
  window.addEventListener('mdb:status', (e) => {
    const env = e.detail && e.detail.status && e.detail.status.env;
    if (env && !state.selectedEnv) state.selectedEnv = env;
    if (state.viewActive && state.subTab === 'backups') loadBackups();
  });
  window.addEventListener('mdb:solution', (e) => {
    const env = e.detail && e.detail.env;
    if (env) state.selectedEnv = env;
  });
  window.addEventListener('beforeunload', () => {
    stopJobPoll();
    if (state.proxyTimer) clearInterval(state.proxyTimer);
  });

  applyLang();
  const viewSection = document.getElementById('view-ops');
  if (viewSection && !viewSection.hidden) enterOps();
})();

// Cyber-Bento frontend controller for MDB Web UI (MySQL 8.4/9.7 & Multi-DB shell).
(() => {
  'use strict';

  // French overrides for static HTML [data-i18n] nodes (English is the default).
  const FR_STATIC = {
    title: 'Console InnoDB Cluster', navOver: "Vue d'ensemble", navWb: 'Workbench SQL',
    navDs: 'Bases test_db', navAdm: 'Admin GR', navCat: 'Solutions', navOps: 'Ops & Proxies',
    auto: 'Auto 5s', ref: 'Actualiser', pKick: 'ROUTAGE PROXY', pBks: 'Backends & Sondes',
    cPrx: 'Proxy', cSrv: 'Serveur', cSt: 'État', cChk: 'Check', cSes: 'Sess', cTrf: 'Trafic',
    wKick: 'WORKBENCH SQL MULTI-NŒUDS', wTitle: 'Console SQL par cible', run: 'Exécuter',
    hist: "Historique de l'onglet", dKick: 'JEUX DE DONNÉES TEST_DB', dTitle: 'Injecteur de bases',
    hOver: 'Santé HAProxy en direct et télémétrie Group Replication (rôle, lecture seule, TLS, connexions, GTID).',
    hWb: 'Chaque onglet cible indépendamment un nœud MySQL ou HAProxy avec son propre SQL, schéma, résultat et historique.',
    hDs: 'Injectez une base test_db sur le nœud primaire et vérifiez sa réplication Group Replication sur tous les nœuds.'
  };

  // Dynamic strings indexed as [English, French].
  const DYN = {
    noBk: ['No HAProxy CSV telemetry.', 'Aucune donnée HAProxy CSV.'],
    noNodes: ['No active cluster nodes. Start an environment in Solutions.', 'Aucun nœud actif. Démarrez une solution dans Solutions.'],
    openSol: ['Open Solutions', 'Ouvrir Solutions'],
    helpOn: ['Help: ON', 'Aide: ON'],
    helpOff: ['Help: OFF', 'Aide: OFF']
  };

  const lsGet = (k) => { try { return localStorage.getItem(k); } catch { return null; } };
  const lsSet = (k, v) => { try { localStorage.setItem(k, v); } catch {} };

  const st = {
    lang: lsGet('mdb_lang') === 'fr' ? 'fr' : 'en',
    help: lsGet('mdb_help') !== '0',
    view: 'overview', auto: true, status: null, ds: null, dbSig: '',
    tab: '', tabs: {}, job: null, jobId: null, busy: false, poll: null, jpoll: null
  };

  const $ = (id) => document.getElementById(id);
  const t = (k) => (DYN[k] ? DYN[k][st.lang === 'fr' ? 1 : 0] : (st.lang === 'fr' && FR_STATIC[k]) || k);
  const esc = (v) => String(v == null ? '' : v).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const bdg = (c, s) => `<span class="badge ${c}">${esc(s)}</span>`;
  const safeUrl = (u) => typeof u === 'string' && (/^https?:\/\//i.test(u) || /^\/[^/]/.test(u)) ? u : '#';
  const fmtB = (n) => { const v = +n || 0; return v < 1024 ? `${v}B` : v < 1048576 ? `${(v / 1024).toFixed(1)}K` : `${(v / 1048576).toFixed(1)}M`; };
  const fmtUp = (s) => {
    const n = Math.max(0, +s || 0), m = (n / 60) | 0, h = (m / 60) | 0, d = (h / 24) | 0;
    return d ? `${d}d ${h % 24}h` : h ? `${h}h ${m % 60}m` : m ? `${m}m` : `${n}s`;
  };
  const sGtid = (g) => {
    if (!g) return '—';
    const c = String(g).replace(/\s+/g, '');
    return c.length > 22 ? `${c.slice(0, 8)}…${c.slice(-10)}` : c;
  };

  function banner(id, msg) {
    const el = $(id);
    if (!el) return;
    el.textContent = msg || '';
    el.classList.toggle('hidden', !msg);
  }

  function toast(msg, kind = 'info') {
    const box = $('toasts');
    if (!box) return;
    const el = document.createElement('div');
    el.className = `toast ${kind}`;
    el.textContent = msg;
    box.appendChild(el);
    setTimeout(() => el.remove(), 3500);
  }

  async function api(path, opts = {}) {
    const o = { ...opts };
    if (o.body && typeof o.body === 'object' && !(o.body instanceof FormData)) {
      o.body = JSON.stringify(o.body);
      o.headers = { 'Content-Type': 'application/json', ...(o.headers || {}) };
    }
    const res = await fetch(path, o);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      const err = new Error(data.error || `HTTP ${res.status}`);
      err.status = res.status;
      err.data = data;
      throw err;
    }
    return data;
  }

  function showView(name) {
    st.view = name;
    document.querySelectorAll('.view-section').forEach((s) => { s.hidden = s.id !== `view-${name}`; });
    document.querySelectorAll('.nav-btn').forEach((b) => {
      const on = b.dataset.view === name;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', String(on));
    });
    window.dispatchEvent(new CustomEvent('mdb:view', { detail: { view: name } }));
  }

  function openSolution(envId, view = 'overview') {
    showView(view);
    if (envId) window.dispatchEvent(new CustomEvent('mdb:solution', { detail: { env: envId } }));
    refreshStatus();
  }

  function applyHelp() {
    document.body.classList.toggle('hide-help', !st.help);
    const b = $('btn-help-toggle');
    b.classList.toggle('on', st.help);
    b.setAttribute('aria-pressed', String(st.help));
    b.textContent = t(st.help ? 'helpOn' : 'helpOff');
    window.dispatchEvent(new CustomEvent('mdb:help', { detail: { visible: st.help } }));
  }

  function applyLang() {
    document.documentElement.lang = st.lang;
    document.querySelectorAll('[data-i18n]').forEach((el) => {
      if (!el.dataset.en) el.dataset.en = el.textContent;
      el.textContent = st.lang === 'fr' && FR_STATIC[el.dataset.i18n] ? FR_STATIC[el.dataset.i18n] : el.dataset.en;
    });
    document.querySelectorAll('.seg-b').forEach((b) => b.classList.toggle('active', b.dataset.lang === st.lang));
    applyHelp();
    st.dbSig = '';
    renderProxy();
    renderNodes();
    onLangSync();
    window.dispatchEvent(new CustomEvent('mdb:lang', { detail: { lang: st.lang } }));
  }

  function renderProxy() {
    const s = st.status, p = s && s.proxy;
    if (!p) return;
    $('env-pill').textContent = s.env || 'innodb';
    const ver = s.engine_version || (s.nodes && s.nodes[0] && s.nodes[0].member_version) || '';
    if (ver) $('ver-pill').textContent = `MySQL ${ver}`;
    $('p-name').textContent = p.container || 'haproxy';
    const up = p.state === 'running';
    $('p-state').className = `badge ${up ? 'grn' : 'red'}`;
    $('p-state').textContent = p.state || 'stopped';
    const a = $('p-stats');
    a.href = safeUrl(p.stats_url);
    a.innerHTML = `<span class="dot ${p.stats_reachable ? 'grn' : 'red'}"></span>Stats${p.stats_port ? ` :${esc(p.stats_port)}` : ''}`;
    banner('p-err', p.error);

    const fes = (p.frontends && p.frontends.length) ? p.frontends : [
      { name: `RW :${p.rw_port || 6446}`, status: up ? 'OPEN' : 'DOWN', scur: 0, smax: 0, stot: 0, bin: 0, bout: 0 },
      { name: `RO :${p.ro_port || 6447}`, status: up ? 'OPEN' : 'DOWN', scur: 0, smax: 0, stot: 0, bin: 0, bout: 0 }
    ];
    $('p-fe').innerHTML = fes.map((f) => `
      <div class="fe">
        <div class="chd"><span class="mono">${esc(f.name)}</span>${bdg(f.status === 'OPEN' ? 'grn' : 'amb', f.status || '--')}</div>
        <div class="chd num mut mono"><span>${esc(f.scur)}/${esc(f.smax)} (${esc(f.stot)})</span><span>↓${fmtB(f.bin)} ↑${fmtB(f.bout)}</span></div>
      </div>`).join('');

    const bks = Array.isArray(p.backends) ? p.backends : [];
    $('p-bk').innerHTML = bks.length ? bks.map((b) => `
      <tr>
        <td>${esc(b.proxy)}</td>
        <td>${esc(b.server)}</td>
        <td>${bdg(String(b.status || '').startsWith('UP') ? 'grn' : 'red', b.status)}</td>
        <td>${esc(b.check_status || '—')} <span class="mut">${esc(b.check_duration_ms ?? 0)}ms</span></td>
        <td>${esc(b.scur)}/${esc(b.stot)}</td>
        <td>↓${fmtB(b.bin)} ↑${fmtB(b.bout)}</td>
      </tr>`).join('') : `<tr><td colspan="6" class="mut">${esc(t('noBk'))}</td></tr>`;
  }

  function renderNodes() {
    const nodes = (st.status && Array.isArray(st.status.nodes)) ? st.status.nodes : [];
    const on = nodes.filter((n) => n.member_state === 'ONLINE' && n.reachable).length;
    const cp = $('cl-pill');
    cp.className = `badge ${nodes.length && on === nodes.length ? 'grn' : on > 0 ? 'amb' : 'red'}`;
    cp.textContent = nodes.length ? `${on}/${nodes.length} ONLINE` : '--';

    if (!nodes.length) {
      $('nodes').innerHTML = `
        <article class="card node pri">
          <div class="empty">${esc(t('noNodes'))}</div>
          <div><button type="button" class="btn sm pri" data-open-cat="1">${esc(t('openSol'))}</button></div>
        </article>`;
      return;
    }
    // Sort primary node first so it occupies the full-width 2x1 Cyber-Bento hero slot.
    const sorted = [...nodes].sort((a, b) => (b.member_role === 'PRIMARY') - (a.member_role === 'PRIMARY'));
    $('nodes').innerHTML = sorted.map((n) => {
      const pri = n.member_role === 'PRIMARY';
      const sc = n.member_state === 'ONLINE' ? 'grn' : n.member_state === 'RECOVERING' ? 'amb' : 'red';
      const ro = n.read_only ? (n.super_read_only ? 'SRO' : 'RO') : 'RW';
      const dbs = Array.isArray(n.databases) ? n.databases : [];
      return `
        <article class="card node ${pri ? 'pri' : ''}">
          <div class="chd">
            <div class="row">
              <span class="dot ${n.reachable ? sc : 'red'}"></span>
              <h3>${esc(n.id || n.container)}</h3>
              <span class="port">:${esc(n.host_port)}</span>
              ${bdg(pri ? 'grn' : 'cyan', n.member_role || 'NODE')}
              ${bdg(sc, n.member_state || n.docker_state || 'DOWN')}
              ${bdg(n.read_only ? 'amb' : 'grn', ro)}
            </div>
            <button type="button" class="btn sm" data-jump="${esc(n.id)}" data-tip="Open SQL tab for this node">SQL ↗</button>
          </div>
          <div class="kv-g">
            <div class="kv"><b>Version</b><span class="num">${esc(n.member_version || '—')}</span></div>
            <div class="kv"><b>TLS</b><span title="${esc(n.ssl_cipher)}">${esc(n.ssl_cipher || '—')}</span></div>
            <div class="kv"><b>Conn / Up</b><span class="num">${esc(n.threads_connected ?? 0)} · ${fmtUp(n.uptime_sec)}</span></div>
            <div class="kv"><b>GTID</b><span class="num" title="${esc(n.gtid_executed)}">${esc(sGtid(n.gtid_executed))}</span></div>
          </div>
          ${dbs.length ? `<div class="row sm-gap">${dbs.map((d) => `<span class="pill">${esc(d)}</span>`).join('')}</div>` : ''}
          ${n.error ? `<div class="banner err">${esc(n.error)}</div>` : ''}
        </article>`;
    }).join('');
  }

  async function refreshStatus() {
    if (st.busy) return;
    st.busy = true;
    try {
      st.status = await api('/api/status');
      banner('g-err', '');
      $('sync-ts').textContent = new Date().toTimeString().slice(0, 8);
      renderProxy();
      renderNodes();
      onStatusSync();
      window.dispatchEvent(new CustomEvent('mdb:status', { detail: { status: st.status } }));
    } catch (e) { banner('g-err', e.message); }
    finally { st.busy = false; }
  }

  const setPoll = () => { clearInterval(st.poll); st.poll = st.auto ? setInterval(refreshStatus, 5000) : null; };

  // Feature hooks populated by the Workbench & Dataset Injector section.
  let onLangSync = () => {};
  let onStatusSync = () => {};
  let onManualRefresh = () => {};
  let openSqlTab = () => showView('workbench');

  // Expose shared runtime hook for additive admin.js, catalog.js, and ops.js modules.
  window.MDB = {
    api, t, esc, toast, showView, openSolution, refreshStatus,
    openSqlTab: (id) => openSqlTab(id),
    get lang() { return st.lang; },
    get status() { return st.status; },
    get helpVisible() { return st.help; }
  };

  // Delegated click handler for topbar navigation and global controls.
  document.addEventListener('click', (e) => {
    const el = e.target.closest('[data-view],[data-lang],[data-jump],[data-open-cat],#btn-auto,#btn-ref,#btn-help-toggle');
    if (!el) return;
    if (el.dataset.view) return showView(el.dataset.view);
    if (el.dataset.lang) { st.lang = el.dataset.lang; lsSet('mdb_lang', st.lang); return applyLang(); }
    if (el.dataset.jump) return openSqlTab(el.dataset.jump);
    if (el.dataset.openCat) return showView('catalog');
    if (el.id === 'btn-auto') {
      st.auto = !st.auto;
      el.classList.toggle('on', st.auto);
      el.setAttribute('aria-pressed', String(st.auto));
      return setPoll();
    }
    if (el.id === 'btn-ref') { refreshStatus(); return onManualRefresh(); }
    if (el.id === 'btn-help-toggle') { st.help = !st.help; lsSet('mdb_help', st.help ? '1' : '0'); return applyHelp(); }
  });

  // WORKBENCH_AND_DATASETS_HOOK

  applyLang();
  refreshStatus();
  onManualRefresh();
  setPoll();
})();

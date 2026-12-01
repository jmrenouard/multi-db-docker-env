/* All-Database Solutions (32 environments) Administration Control Center */
(() => {
  'use strict';

  const root = document.getElementById('cat-root');
  if (!root) return;

  const $ = (id) => document.getElementById(id);
  const M = () => window.MDB || {};
  const api = (path, opts) => (M().api ? M().api(path, opts) : Promise.reject(new Error('MDB API unavailable')));
  const toast = (msg, kind) => { if (M().toast) M().toast(msg, kind); };
  const lang = () => (M().lang === 'fr' ? 'fr' : 'en');

  // Snapshot SSR English strings so HTML stays the single source of truth.
  const enBase = {};
  root.querySelectorAll('[data-ct]').forEach((n) => { enBase[n.dataset.ct] = n.textContent; });

  const FR = {
    close: 'Fermer', kpiTotal: 'Solutions', kpiRunning: 'En cours', kpiContainers: 'Conteneurs actifs',
    kpiEngines: 'Moteurs', all: 'Tous', standalone: 'Standalone', cluster: 'Cluster',
    runningOnly: 'Actifs uniquement', refresh: 'Actualiser', empty: 'Aucune solution ne correspond aux filtres.',
    back: '\u2190 Catalogue', grAdmin: 'Admin GR', tabNodes: 'Noeuds & Telemetrie', tabConsole: 'Console Requetes',
    tabAdmin: 'Sessions & Admin', tabDatasets: 'Bases Test (test_db)', tabLogs: 'Logs Direct',
    db: 'Base', run: 'Executer', node: 'Conteneur', sessions: 'Sessions actives', databases: 'Bases & Tailles',
    users: 'Utilisateurs & Roles', tail: 'Lignes',
    helpCatalog: 'Pilotez les 32 environnements sur 7 moteurs : demarrer, stopper (volumes conserves), redemarrer, supprimer (volumes purges), tester ou administrer.',
    helpNodes: 'Etat temps reel par conteneur, version, role et ports. Demarrez/stoppez/redemarrez un pod ou lancez un switchover HA.',
    helpConsole: 'Choisissez un onglet conteneur pour executer SQL ou mongosh via stdin (timeout 15s). Ctrl+Enter pour lancer.',
    helpAdmin: 'Consultez les sessions actives, annulez ou tuez un backend (MySQL, MariaDB, Percona, PostgreSQL), bases et roles.',
    helpDatasets: 'Decouvrez et injectez les jeux test_db (Sakila, Employees, Sirene) sur MySQL, MariaDB, Percona ou PostgreSQL.',
    helpLogs: 'Affichez les logs stdout/stderr masques de chaque conteneur avec limite de lignes.',
  };

  // Dynamic UI labels (English default, French optional) and concise English tooltips.
  const DYN = {
    en: {
      start: 'Start', stop: 'Stop', restart: 'Restart', del: 'Delete', test: 'Test', manage: 'Manage',
      query: 'Query', promote: 'Promote', switchover: 'Switchover', confirm: 'Confirm', cancel: 'Cancel',
      running: 'RUNNING', stopped: 'STOPPED', killQ: 'Kill Query', killC: 'Kill Conn',
      inject: 'Inject', reinject: 'Re-inject', installed: 'INSTALLED', available: 'AVAILABLE', missing: 'MISSING',
      noNodes: 'No containers found for this environment.', noRows: 'No entries.',
      dsUnsupported: 'Test DB injection is supported for MySQL, MariaDB, Percona, and PostgreSQL solutions.',
      searchPh: 'Search ID, engine, port...', rows: 'rows', truncated: 'truncated',
    },
    fr: {
      start: 'Demarrer', stop: 'Stopper', restart: 'Redemarrer', del: 'Supprimer', test: 'Tester', manage: 'Gerer',
      query: 'Requete', promote: 'Promouvoir', switchover: 'Switchover', confirm: 'Confirmer', cancel: 'Annuler',
      running: 'ACTIF', stopped: 'ARRETE', killQ: 'Kill Req', killC: 'Kill Conn',
      inject: 'Injecter', reinject: 'Re-injecter', installed: 'INSTALLE', available: 'DISPONIBLE', missing: 'ABSENT',
      noNodes: 'Aucun conteneur detecte pour cet environnement.', noRows: 'Aucune entree.',
      dsUnsupported: 'L injection test_db est supportee sur MySQL, MariaDB, Percona et PostgreSQL.',
      searchPh: 'Filtrer par ID, moteur, port...', rows: 'lignes', truncated: 'tronque',
    },
  };
  const TIPS = {
    start: 'Start environment via mdb up', stop: 'Stop containers (keep volumes)',
    restart: 'Restart environment containers', del: 'Remove containers and volumes',
    test: 'Run environment health test', manage: 'Open per-node admin workspace',
    gr: 'Open MySQL Group Replication Admin tab', switchover: 'Trigger HA primary switchover',
    nodeStart: 'Start this container', nodeStop: 'Stop this container',
    nodeRestart: 'Restart this container', query: 'Open query console for this container',
    promote: 'Promote this node to primary', killQ: 'Cancel active statement',
    killC: 'Terminate client backend', inject: 'Inject test_db dataset asynchronously',
  };
  const tr = (k) => (DYN[lang()] && DYN[lang()][k]) || DYN.en[k] || k;

  const ENGINE_LABELS = {
    all: 'All', mysql: 'MySQL', mariadb: 'MariaDB', percona: 'Percona',
    postgres: 'PostgreSQL', mongodb: 'MongoDB', cockroachdb: 'CockroachDB', yugabytedb: 'YugabyteDB',
  };

  const state = {
    solutions: [],
    engines: ['mysql', 'mariadb', 'percona', 'postgres', 'mongodb', 'cockroachdb', 'yugabytedb'],
    filters: { engine: 'all', category: 'all', status: 'all', q: '' },
    jobId: null,
    jobTimer: null,
    wsEnv: null,
    wsData: null,
    wsTab: 'nodes',
    qTarget: null,
    qDrafts: {},
    qResults: {},
    admData: null,
    dsData: null,
  };

  // Safe DOM construction helpers (zero innerHTML).
  function el(tag, attrs, ...children) {
    const node = document.createElement(tag);
    if (attrs) {
      for (const [k, v] of Object.entries(attrs)) {
        if (v === undefined || v === null || v === false) continue;
        if (k === 'cls') node.className = v;
        else if (k === 'text') node.textContent = String(v);
        else if (k === 'on') Object.entries(v).forEach(([ev, fn]) => node.addEventListener(ev, fn));
        else if (k === 'tip') node.dataset.tip = v;
        else if (k in node && k !== 'list' && k !== 'role') node[k] = v;
        else node.setAttribute(k, v === true ? '' : String(v));
      }
    }
    for (const c of children) {
      if (c === undefined || c === null || c === false) continue;
      node.appendChild(typeof c === 'object' ? c : document.createTextNode(String(c)));
    }
    return node;
  }

  function clear(node) { node.replaceChildren(); }

  function setErr(id, msg) {
    const box = $(id);
    box.textContent = msg || '';
    box.hidden = !msg;
  }

  function mkBtn(label, cls, tip, onClick) {
    return el('button', { type: 'button', cls: 'btn sm' + (cls ? ' ' + cls : ''), tip, text: label, on: { click: onClick } });
  }

  // Inline confirmation button avoiding blocking browser dialogs.
  function confirmBtn(label, cls, tip, onConfirm) {
    const wrap = el('span', { cls: 'cat-row' });
    const showIdle = () => {
      clear(wrap);
      wrap.appendChild(mkBtn(label, cls, tip, showAsk));
    };
    const showAsk = () => {
      clear(wrap);
      wrap.appendChild(el('span', { cls: 'cat-confirm' },
        mkBtn(tr('confirm'), 'cat-btn-err', tip, () => { showIdle(); onConfirm(); }),
        mkBtn(tr('cancel'), '', '', showIdle),
      ));
    };
    showIdle();
    return wrap;
  }

  // Extension hooks wired by subsequent modules in this file.
  let runLifecycle = () => {};
  let checkRunningJobs = () => {};
  let openWorkspace = () => {};
  let onLangWorkspace = () => {};

  function applyLang() {
    const isFr = lang() === 'fr';
    root.querySelectorAll('[data-ct]').forEach((n) => {
      const k = n.dataset.ct;
      n.textContent = isFr ? (FR[k] || enBase[k] || '') : (enBase[k] || '');
    });
    $('cat-search').placeholder = tr('searchPh');
    renderEnginePills();
    renderCatalog();
    onLangWorkspace();
  }

  // --- Catalog Overview & Multi-Engine Filter Bar ---

  function renderEnginePills() {
    const box = $('cat-eng-pills');
    clear(box);
    ['all', ...state.engines].forEach((eng) => {
      const label = eng === 'all' ? (lang() === 'fr' ? FR.all : 'All') : (ENGINE_LABELS[eng] || eng);
      box.appendChild(el('button', {
        type: 'button',
        cls: 'cat-pill' + (state.filters.engine === eng ? ' on' : ''),
        text: label,
        on: { click: () => { state.filters.engine = eng; renderEnginePills(); renderCatalog(); } },
      }));
    });
  }

  async function loadCatalog(checkJobs) {
    setErr('cat-err', '');
    try {
      const data = await api('/api/catalog/solutions');
      state.solutions = Array.isArray(data.solutions) ? data.solutions : [];
      if (Array.isArray(data.engines) && data.engines.length) state.engines = data.engines;
      $('cat-kpi-total').textContent = String(data.total ?? state.solutions.length);
      $('cat-kpi-running').textContent = String(data.running_count ?? state.solutions.filter((s) => s.running).length);
      $('cat-kpi-ctrs').textContent = String(data.active_containers ?? 0);
      $('cat-kpi-engines').textContent = String(state.engines.length);
      renderEnginePills();
      renderCatalog();
      if (checkJobs && !state.jobId) checkRunningJobs();
    } catch (err) {
      setErr('cat-err', err.message || 'Failed to load catalog');
    }
  }

  function renderCatalog() {
    const grid = $('cat-grid');
    clear(grid);
    const f = state.filters;
    const q = f.q.trim().toLowerCase();
    const filtered = state.solutions.filter((s) => {
      if (f.engine !== 'all' && s.engine !== f.engine) return false;
      if (f.category !== 'all' && s.category !== f.category) return false;
      if (f.status === 'running' && !s.running) return false;
      if (!q) return true;
      const cNames = (s.containers || []).map((c) => c.name);
      const hay = [s.id, s.engine, s.version, s.category, s.description, String(s.default_port || ''), ...cNames].join(' ').toLowerCase();
      return hay.includes(q);
    });
    $('cat-empty').hidden = filtered.length > 0;
    filtered.forEach((s) => grid.appendChild(renderSolutionCard(s)));
  }

  function jumpGR(envId) {
    if (typeof M().openSolution === 'function') M().openSolution(envId, 'admin');
    else if (typeof M().showView === 'function') M().showView('admin');
  }

  function renderSolutionCard(s) {
    const ctrs = s.running_containers ?? (s.containers ? s.containers.length : 0);
    const hasCtrs = ctrs > 0 || (s.containers && s.containers.length > 0);
    const acts = el('div', { cls: 'cat-sol-act' });

    if (s.running) {
      acts.appendChild(mkBtn(tr('manage'), 'pri', TIPS.manage, () => openWorkspace(s.id)));
      acts.appendChild(mkBtn(tr('restart'), '', TIPS.restart, () => runLifecycle(s.id, 'restart', true)));
      acts.appendChild(confirmBtn(tr('stop'), 'cat-btn-warn', TIPS.stop, () => runLifecycle(s.id, 'stop', true)));
      acts.appendChild(confirmBtn(tr('del'), 'cat-btn-err', TIPS.del, () => runLifecycle(s.id, 'delete', true)));
    } else {
      acts.appendChild(mkBtn(tr('start'), 'pri', TIPS.start, () => runLifecycle(s.id, 'up', false)));
      if (hasCtrs) {
        acts.appendChild(mkBtn(tr('manage'), '', TIPS.manage, () => openWorkspace(s.id)));
        acts.appendChild(confirmBtn(tr('del'), 'cat-btn-err', TIPS.del, () => runLifecycle(s.id, 'delete', true)));
      }
    }
    acts.appendChild(mkBtn(tr('test'), '', TIPS.test, () => runLifecycle(s.id, 'test', false)));
    if (s.supports_gr_admin) acts.appendChild(mkBtn(lang() === 'fr' ? FR.grAdmin : 'GR Admin', '', TIPS.gr, () => jumpGR(s.id)));

    return el('article', { cls: 'card cat-sol' + (s.running ? ' run' : '') },
      el('div', { cls: 'cat-sol-hd' },
        el('div', { cls: 'cat-row' },
          el('span', { cls: 'cat-dot ' + (s.running ? 'on' : 'off') }),
          el('span', { cls: 'cat-sol-id', text: s.id }),
        ),
        el('span', { cls: 'badge ' + (s.running ? 'grn' : 'mut'), text: s.running ? tr('running') : tr('stopped') }),
      ),
      el('p', { cls: 'cat-sol-desc', text: s.description || '' }),
      el('div', { cls: 'cat-sol-meta cat-num' },
        el('span', { cls: 'badge cyan', text: (ENGINE_LABELS[s.engine] || s.engine) + ' ' + (s.version || '') }),
        el('span', { cls: 'badge mut', text: s.category || '' }),
        s.default_port ? el('span', { cls: 'cat-mono', text: ':' + s.default_port }) : null,
        el('span', { text: ctrs + ' ctr' }),
      ),
      acts,
    );
  }

  // --- Async Lifecycle Job Drawer ---

  function fillSelect(sel, items, preferred) {
    const prev = preferred || sel.value;
    clear(sel);
    items.forEach((it) => sel.appendChild(el('option', { value: it.value, text: it.label })));
    if (prev && items.some((it) => it.value === prev)) sel.value = prev;
  }

  function stopJobPoll() {
    if (state.jobTimer) clearTimeout(state.jobTimer);
    state.jobTimer = null;
  }

  function attachJob(job) {
    if (!job || !job.id) return;
    stopJobPoll();
    state.jobId = job.id;
    renderJob(job);
    if (job.status === 'running') state.jobTimer = setTimeout(pollJob, 1200);
  }

  function renderJob(job) {
    $('cat-job').hidden = false;
    const badge = $('cat-job-badge');
    badge.textContent = String(job.status || 'running').toUpperCase();
    badge.className = 'badge ' + (job.status === 'succeeded' ? 'grn' : job.status === 'failed' ? 'red' : 'cyan');
    $('cat-job-title').textContent = (job.env || '') + ' \u00b7 ' + (job.action || '');
    const meta = [];
    if (job.status !== 'running') meta.push('exit ' + (job.exit_code ?? 0));
    if (job.error) meta.push(job.error);
    $('cat-job-meta').textContent = meta.join(' \u00b7 ');
    const pre = $('cat-job-log');
    pre.textContent = (job.logs && job.logs.length) ? job.logs.join('\n') : (job.error || 'Running...');
    pre.scrollTop = pre.scrollHeight;
  }

  async function pollJob() {
    const id = state.jobId;
    if (!id) return;
    try {
      const job = await api('/api/catalog/jobs/' + encodeURIComponent(id));
      if (state.jobId !== id) return;
      renderJob(job);
      if (job.status === 'running') {
        state.jobTimer = setTimeout(pollJob, 1200);
        return;
      }
      stopJobPoll();
      toast(job.env + ' ' + job.action + ': ' + job.status, job.status === 'succeeded' ? 'ok' : 'err');
      loadCatalog(false);
      if (state.wsEnv === job.env) {
        await loadWorkspaceStatus();
        if (state.wsTab === 'datasets') loadDatasets();
      }
      if (M().refreshStatus) M().refreshStatus();
    } catch (err) {
      stopJobPoll();
      toast(err.message || 'Job polling failed', 'err');
    }
  }

  runLifecycle = async function (env, action, confirm) {
    try {
      const job = await api('/api/catalog/lifecycle', { method: 'POST', body: { env, action, confirm: !!confirm } });
      attachJob(job);
    } catch (err) {
      toast(err.message || 'Lifecycle request failed', 'err');
    }
  };

  checkRunningJobs = async function () {
    try {
      const res = await api('/api/catalog/jobs');
      const active = (res.jobs || []).find((j) => j.status === 'running');
      if (active) attachJob(active);
    } catch (_) { /* ignore background job probe errors */ }
  };

  // --- Universal Multi-Engine Solution Workspace & Nodes Telemetry ---

  let renderConsole = () => {};
  let loadAdmin = () => {};
  let renderAdminData = () => {};
  let loadDatasets = () => {};
  let renderDatasetsData = () => {};
  let loadLogs = () => {};

  function getTargets(ws) {
    if (ws.targets && ws.targets.length) return ws.targets;
    const nodes = (ws.nodes || []).filter((n) => n.kind === 'node');
    const src = nodes.length ? nodes : (ws.nodes || []);
    return src.map((n) => ({ id: n.container, label: n.role ? n.container + ' (' + n.role + ')' : n.container, container: n.container, kind: n.kind }));
  }

  function switchWsTab(tab, autoLoad = true) {
    state.wsTab = tab;
    root.querySelectorAll('.cat-tab').forEach((b) => b.classList.toggle('on', b.dataset.wtab === tab));
    ['nodes', 'console', 'admin', 'datasets', 'logs'].forEach((t) => {
      $('cat-pane-' + t).hidden = t !== tab;
    });
    if (!autoLoad || !state.wsData) return;
    if (tab === 'admin') loadAdmin();
    else if (tab === 'datasets') loadDatasets();
    else if (tab === 'logs') loadLogs();
  }

  openWorkspace = async function (envId, tab, container) {
    state.wsEnv = envId;
    state.wsData = null;
    state.qTarget = container || null;
    state.qDrafts = {};
    state.qResults = {};
    state.admData = null;
    state.dsData = null;
    $('cat-q-db').value = '';
    clear($('cat-q-out'));
    clear($('cat-q-meta'));
    $('cat-log-out').textContent = '';
    setErr('cat-ws-err', '');
    setErr('cat-q-err', '');
    $('cat-browser').hidden = true;
    $('cat-ws').hidden = false;
    switchWsTab(tab || 'nodes', false);
    await loadWorkspaceStatus(container);
    if (state.wsTab === 'admin') loadAdmin();
    else if (state.wsTab === 'datasets') loadDatasets();
    else if (state.wsTab === 'logs') loadLogs();
  };

  function closeWorkspace() {
    state.wsEnv = null;
    state.wsData = null;
    $('cat-ws').hidden = true;
    $('cat-browser').hidden = false;
    loadCatalog(false);
  }

  async function loadWorkspaceStatus(preferredCtr) {
    if (!state.wsEnv) return;
    setErr('cat-ws-err', '');
    try {
      const data = await api('/api/solution/' + encodeURIComponent(state.wsEnv) + '/status');
      state.wsData = data;
      if (preferredCtr) state.qTarget = preferredCtr;
      renderWorkspace();
    } catch (err) {
      setErr('cat-ws-err', err.message || 'Failed to load solution status');
    }
  }

  function renderWorkspace() {
    const ws = state.wsData;
    if (!ws) return;
    $('cat-ws-id').textContent = ws.env;
    $('cat-ws-eng').textContent = (ENGINE_LABELS[ws.engine] || ws.engine) + ' ' + (ws.version || '');
    $('cat-ws-cat').textContent = ws.category || '';
    const st = $('cat-ws-state');
    st.textContent = ws.running ? tr('running') : tr('stopped');
    st.className = 'badge ' + (ws.running ? 'grn' : 'mut');
    $('cat-ws-gr').hidden = !ws.supports_gr_admin;

    const swBox = $('cat-ws-sw-box');
    clear(swBox);
    if (ws.supports_switchover && ws.running) {
      swBox.appendChild(confirmBtn(tr('switchover'), 'cat-btn-warn', TIPS.switchover, () => runSwitchover('')));
    }

    renderNodes(ws);
    renderConsole(ws);

    const targets = getTargets(ws);
    const targetOpts = targets.map((t) => ({ value: t.container, label: t.label || t.container }));
    const allOpts = (ws.nodes || []).map((n) => ({ value: n.container, label: n.container + (n.kind ? ' [' + n.kind + ']' : '') }));
    fillSelect($('cat-adm-ctr'), targetOpts.length ? targetOpts : allOpts);
    fillSelect($('cat-ds-ctr'), targetOpts.length ? targetOpts : allOpts);
    fillSelect($('cat-log-ctr'), allOpts.length ? allOpts : targetOpts);
  }

  onLangWorkspace = function () {
    if (!state.wsData) return;
    renderWorkspace();
    if (state.admData) renderAdminData(state.admData);
    if (state.dsData) renderDatasetsData(state.dsData);
  };

  function renderNodes(ws) {
    const grid = $('cat-nodes-grid');
    clear(grid);
    const nodes = ws.nodes || [];
    if (!nodes.length) {
      grid.appendChild(el('div', { cls: 'card cat-empty', text: tr('noNodes') }));
      return;
    }
    nodes.forEach((n) => {
      const isUp = n.state === 'running';
      const roleCls = n.role === 'PRIMARY' ? 'grn' : n.role ? 'cyan' : 'mut';
      const kv = el('dl', { cls: 'cat-kv cat-num' });
      const addKV = (k, v) => { if (v !== undefined && v !== null && v !== '') kv.append(el('dt', { text: k }), el('dd', { text: String(v) })); };
      addKV('Service', n.service);
      addKV('Status', n.status);
      addKV('Version', n.engine_version);
      if (n.reachable) addKV('Read-Only', n.read_only ? 'ON' : 'OFF');
      addKV('Ports', n.ports);
      if (n.databases && n.databases.length) addKV('Databases', n.databases.join(', '));
      if (n.extra) Object.entries(n.extra).forEach(([k, v]) => addKV(k, v));

      const acts = el('div', { cls: 'cat-sol-act' });
      if (isUp) {
        if (n.kind === 'node') {
          acts.appendChild(mkBtn(tr('query'), 'pri', TIPS.query, () => {
            state.qTarget = n.container;
            renderConsole(ws);
            switchWsTab('console', false);
          }));
        }
        acts.appendChild(confirmBtn(tr('restart'), '', TIPS.nodeRestart, () => runNodeAction(n.container, 'restart')));
        acts.appendChild(confirmBtn(tr('stop'), 'cat-btn-warn', TIPS.nodeStop, () => runNodeAction(n.container, 'stop')));
        if (ws.supports_switchover && n.kind === 'node' && n.role !== 'PRIMARY') {
          acts.appendChild(confirmBtn(tr('promote'), 'cat-btn-warn', TIPS.promote, () => runSwitchover(n.container)));
        }
      } else {
        acts.appendChild(mkBtn(tr('start'), 'pri', TIPS.nodeStart, () => runNodeAction(n.container, 'start')));
      }

      grid.appendChild(el('article', { cls: 'card cat-node' },
        el('div', { cls: 'cat-sol-hd' },
          el('div', { cls: 'cat-row' },
            el('span', { cls: 'cat-dot ' + (isUp ? 'on' : 'off') }),
            el('strong', { cls: 'cat-sol-id', text: n.container }),
          ),
          el('div', { cls: 'cat-row' },
            n.kind ? el('span', { cls: 'badge mut', text: n.kind }) : null,
            n.role ? el('span', { cls: 'badge ' + roleCls, text: n.role }) : null,
            el('span', { cls: 'badge ' + (isUp ? 'grn' : 'red'), text: n.state || 'unknown' }),
          ),
        ),
        kv,
        n.error ? el('div', { cls: 'banner err', text: n.error }) : null,
        acts,
      ));
    });
  }

  async function runNodeAction(container, action) {
    try {
      const res = await api('/api/solution/' + encodeURIComponent(state.wsEnv) + '/node-action', {
        method: 'POST', body: { container, action, confirm: true },
      });
      toast(container + ': ' + action + (res.ok ? ' OK' : ' failed'), res.ok ? 'ok' : 'err');
      await loadWorkspaceStatus();
    } catch (err) {
      toast(err.message || 'Node action failed', 'err');
    }
  }

  async function runSwitchover(target) {
    try {
      const res = await api('/api/solution/' + encodeURIComponent(state.wsEnv) + '/switchover', {
        method: 'POST', body: { target: target || '', confirm: true },
      });
      toast(res.message || (res.ok ? 'Switchover completed' : 'Switchover unavailable'), res.ok ? 'ok' : 'err');
      await loadWorkspaceStatus();
    } catch (err) {
      toast(err.message || 'Switchover failed', 'err');
    }
  }

  $('cat-job-close').addEventListener('click', () => {
    stopJobPoll();
    state.jobId = null;
    $('cat-job').hidden = true;
  });
  $('cat-ws-back').addEventListener('click', closeWorkspace);
  $('cat-ws-gr').addEventListener('click', () => { if (state.wsEnv) jumpGR(state.wsEnv); });
  $('cat-ws-refresh').addEventListener('click', async () => {
    await loadWorkspaceStatus();
    if (state.wsTab === 'admin') loadAdmin();
    else if (state.wsTab === 'datasets') loadDatasets();
    else if (state.wsTab === 'logs') loadLogs();
  });
  root.querySelectorAll('.cat-tab').forEach((b) => b.addEventListener('click', () => switchWsTab(b.dataset.wtab)));

  // --- Base Event Wiring ---

  function bindPillGroup(id, attr, key) {
    $(id).addEventListener('click', (e) => {
      const btn = e.target.closest('button[data-' + attr + ']');
      if (!btn) return;
      state.filters[key] = btn.dataset[attr];
      $(id).querySelectorAll('.cat-pill').forEach((p) => p.classList.toggle('on', p === btn));
      renderCatalog();
    });
  }

  bindPillGroup('cat-cat-pills', 'cat', 'category');
  bindPillGroup('cat-st-pills', 'st', 'status');
  $('cat-search').addEventListener('input', (e) => { state.filters.q = e.target.value; renderCatalog(); });
  $('cat-refresh').addEventListener('click', () => loadCatalog(false));

  window.addEventListener('mdb:view', (e) => {
    if (e.detail && e.detail.view === 'catalog') loadCatalog(true);
  });
  window.addEventListener('mdb:lang', applyLang);

  applyLang();
  const sec = document.getElementById('view-catalog');
  if (sec && !sec.hidden) loadCatalog(true);
})();

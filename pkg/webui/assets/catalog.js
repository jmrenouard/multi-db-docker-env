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

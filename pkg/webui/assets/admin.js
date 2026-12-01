// MySQL Group Replication Administration controller (zero-XSS DOM builders)
(() => {
  'use strict';

  const root = document.getElementById('adm-root');
  if (!root) return;

  const $ = (id) => document.getElementById(id);
  const mdb = () => window.MDB || {};
  const lang = () => (mdb().lang === 'fr' ? 'fr' : 'en');
  const SYS_DBS = new Set(['mysql', 'information_schema', 'performance_schema', 'sys']);

  // English default dynamic strings; static HTML defaults are snapshotted in data-en
  const EN = {
    promote: 'Promote', start_gr: 'Start GR', stop_gr: 'Stop GR',
    to_multi: 'Switch to Multi-Primary', to_single: 'Switch to Single-Primary',
    kill_q: 'Kill Query', kill_c: 'Kill Conn', drop: 'Drop', lock: 'Lock',
    unlock: 'Unlock', tune: 'Tune', locked: 'Locked', sys: 'System',
    active: 'ACTIVE', blocked: 'LOCKED', empty: 'No data available',
    hap_ok: 'HAProxy aligned', hap_bad: 'HAProxy mismatch',
    q_risk: 'Quorum loss risk: force STOP GROUP_REPLICATION with <= 2 online members',
    cfm_prom: 'Promote this secondary node to group PRIMARY?',
    cfm_multi: 'Switch cluster to Multi-Primary mode?',
    cfm_single: 'Switch cluster to Single-Primary mode?',
    cfm_start: 'Start Group Replication on this node?',
    cfm_stop: 'Stop Group Replication on this node?',
    cfm_kill: 'Terminate the selected MySQL query or connection?',
    cfm_drop_db: 'Permanently drop this database on the primary?',
    cfm_drop_u: 'Permanently drop this MySQL account?',
    cfm_lock_u: 'Toggle account lock state on the primary?',
    cfm_var: 'Apply live SET GLOBAL change?',
    range: 'Allowed range', values: 'Allowed values', done: 'Action completed',
    tip_prom: 'Elect this secondary as group PRIMARY',
    tip_stop: 'Stop Group Replication on this node',
    tip_start: 'Rejoin this node to Group Replication',
    tip_mode: 'Switch cluster primary topology mode',
    tip_kq: 'Cancel active query on this thread',
    tip_kc: 'Terminate client connection',
    tip_drop_db: 'Drop database on GR primary',
    tip_lock: 'Toggle MySQL account lock',
    tip_drop_u: 'Drop MySQL account on GR primary',
    tip_tune: 'Load variable into Live Tuning form'
  };

  // Optional French translations populated for FR language toggle
  const FR = {};

  const t = (k) => (lang() === 'fr' && FR[k]) || EN[k] || k;

  const st = {
    tab: 'gr', env: '', nodes: [], gr: null, proc: [], schemas: [], selSch: '',
    users: [], vars: [], allow: [], seq: 0, busy: false, pending: null
  };

  // Safe DOM builders (textContent and DOM APIs only)
  function h(tag, cls, txt, attrs) {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (txt !== undefined && txt !== null) n.textContent = String(txt);
    if (attrs) {
      for (const [k, v] of Object.entries(attrs)) {
        if (v !== undefined && v !== null && v !== '') n.setAttribute(k, String(v));
      }
    }
    return n;
  }

  function btn(cls, label, onClick, tip) {
    const b = h('button', 'btn sm ' + (cls || ''), label, { type: 'button', 'data-tip': tip });
    b.addEventListener('click', onClick);
    return b;
  }

  function pill(k, v, title) {
    const p = h('span', 'adm-pill', null, { title });
    p.append(h('span', 'adm-pk', k), h('span', 'adm-mono', v));
    return p;
  }

  function tdBadge(cls, txt) {
    const td = document.createElement('td');
    td.append(h('span', 'badge ' + cls, txt));
    return td;
  }

  function renderRows(tb, cols, items, buildRow) {
    if (!items.length) {
      const tr = document.createElement('tr');
      tr.append(h('td', 'adm-empty', t('empty'), { colspan: cols }));
      tb.replaceChildren(tr);
      return;
    }
    const frag = document.createDocumentFragment();
    for (const item of items) frag.append(buildRow(item));
    tb.replaceChildren(frag);
  }

  const shortId = (u) => (u && u.length > 10 ? u.slice(0, 8) + '…' : (u || '-'));
  const fmtMB = (v) => Number(v || 0).toFixed(2);
  const fmtInt = (v) => Number(v || 0).toLocaleString(lang() === 'fr' ? 'fr-FR' : 'en-US');
  const toast = (msg, kind) => { if (typeof mdb().toast === 'function') mdb().toast(msg, kind); };
  const setErr = (msg) => { const e = $('adm-err'); e.textContent = msg || ''; e.hidden = !msg; };

  async function api(path, opts) {
    if (typeof mdb().api === 'function') return mdb().api(path, opts);
    const init = opts ? { ...opts } : {};
    if (init.body && typeof init.body !== 'string') {
      init.headers = { 'Content-Type': 'application/json', ...(init.headers || {}) };
      init.body = JSON.stringify(init.body);
    }
    const r = await fetch(path, init);
    const d = await r.json().catch(() => ({}));
    if (!r.ok) { const e = new Error(d.error || ('HTTP ' + r.status)); e.status = r.status; e.data = d; throw e; }
    return d;
  }

  async function load(url, onOk) {
    const seq = ++st.seq;
    setErr('');
    try {
      const d = await api(url);
      if (seq === st.seq) onOk(d);
    } catch (e) {
      if (seq === st.seq) setErr(e.message);
    }
  }

  async function postAct(url, body, reload, refreshMain) {
    const r = await api(url, { method: 'POST', body });
    toast(r.message || t('done'), 'ok');
    if (reload) await reload();
    if (refreshMain && typeof mdb().refreshStatus === 'function') mdb().refreshStatus();
  }

  // Dynamic cluster profile sync (supports MySQL 8.4 innodb & MySQL 9.7 innodb97)
  function syncEnv(env, ver) {
    if (!env && !ver) return;
    if (env) st.env = env;
    $('adm-env-badge').textContent = [st.env || env, ver ? ('MySQL ' + ver) : ''].filter(Boolean).join(' · ');
  }

  function syncNodes(list) {
    const ids = (list || []).map((n) => (typeof n === 'string' ? n : (n.id || n.container))).filter(Boolean);
    if (!ids.length) return;
    st.nodes = ids;
    for (const sel of root.querySelectorAll('.adm-nsel')) {
      const cur = sel.value;
      const frag = document.createDocumentFragment();
      for (const id of ids) frag.append(h('option', '', id, { value: id }));
      sel.replaceChildren(frag);
      sel.value = ids.includes(cur) ? cur : ids[0];
    }
  }

  function applyStatus(s) {
    if (!s) return;
    const changed = st.env && s.env && st.env !== s.env;
    syncEnv(s.env, s.engine_version);
    if (Array.isArray(s.nodes) && s.nodes.length) syncNodes(s.nodes);
    if (changed) {
      st.gr = null;
      st.selSch = '';
      const sec = $('view-admin');
      if (sec && !sec.hidden) loadTab();
    }
  }

  function applyLang() {
    for (const el of root.querySelectorAll('[data-ai18n]')) {
      if (!el.dataset.en) el.dataset.en = el.textContent;
      el.textContent = lang() === 'fr' ? (FR[el.dataset.ai18n] || el.dataset.en) : el.dataset.en;
    }
    for (const el of root.querySelectorAll('[data-ai18n-ph]')) {
      if (!el.dataset.enPh) el.dataset.enPh = el.placeholder;
      el.placeholder = lang() === 'fr' ? (FR[el.dataset.ai18nPh] || el.dataset.enPh) : el.dataset.enPh;
    }
    for (const fn of Object.values(renderers)) fn();
  }

  // Inline confirmation bar with quorum guard
  function closeConfirm() {
    st.pending = null;
    $('adm-confirm').hidden = true;
    $('adm-cfm-quorum').hidden = true;
    $('adm-cfm-force').checked = false;
    $('adm-cfm-ok').disabled = false;
  }

  function askConfirm(cfg) {
    st.pending = { run: cfg.run, reqForce: !!cfg.reqForce };
    $('adm-cfm-title').textContent = cfg.title;
    $('adm-cfm-msg').textContent = cfg.msg;
    $('adm-cfm-force').checked = false;
    $('adm-cfm-quorum').hidden = !cfg.qMsg;
    $('adm-cfm-qtxt').textContent = cfg.qMsg || '';
    $('adm-cfm-ok').disabled = !!cfg.reqForce;
    $('adm-confirm').hidden = false;
    $('adm-confirm').scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }

  $('adm-cfm-force').addEventListener('change', () => {
    if (st.pending && st.pending.reqForce) $('adm-cfm-ok').disabled = !$('adm-cfm-force').checked;
  });
  $('adm-cfm-cancel').addEventListener('click', closeConfirm);
  $('adm-cfm-ok').addEventListener('click', async () => {
    if (!st.pending || st.busy) return;
    const { run } = st.pending;
    const force = $('adm-cfm-force').checked;
    st.busy = true;
    $('adm-cfm-ok').disabled = true;
    setErr('');
    try {
      if (!(await run(force))) closeConfirm();
    } catch (e) {
      setErr(e.message);
      toast(e.message, 'err');
      closeConfirm();
    } finally {
      st.busy = false;
      if (!$('adm-confirm').hidden) {
        $('adm-cfm-ok').disabled = !!(st.pending && st.pending.reqForce && !$('adm-cfm-force').checked);
      }
    }
  });

  // Tab loaders and re-render hooks populated by admin modules below
  const loaders = {};
  const renderers = {};

  async function loadTab() {
    closeConfirm();
    if (st.tab !== 'gr' && !st.nodes.length && loaders.gr) await loaders.gr();
    return loaders[st.tab] && loaders[st.tab]();
  }

  for (const b of root.querySelectorAll('.adm-tab')) {
    b.addEventListener('click', () => {
      st.tab = b.dataset.admTab;
      for (const x of root.querySelectorAll('.adm-tab')) {
        const on = x === b;
        x.classList.toggle('is-active', on);
        x.setAttribute('aria-selected', on ? 'true' : 'false');
      }
      for (const p of root.querySelectorAll('.adm-pane')) p.hidden = p.dataset.admPane !== st.tab;
      loadTab();
    });
  }
  $('adm-refresh').addEventListener('click', loadTab);

  window.addEventListener('mdb:lang', applyLang);
  window.addEventListener('mdb:status', (e) => applyStatus(e.detail && e.detail.status));
  window.addEventListener('mdb:solution', (e) => {
    if (e.detail && e.detail.env && e.detail.env !== st.env) {
      st.env = e.detail.env;
      st.gr = null;
      st.nodes = [];
      st.selSch = '';
      syncEnv(st.env, '');
    }
  });
  window.addEventListener('mdb:view', (e) => { if (e.detail && e.detail.view === 'admin') loadTab(); });

  applyStatus(mdb().status);
  applyLang();
  const sec = $('view-admin');
  if (sec && !sec.hidden) loadTab();
})();

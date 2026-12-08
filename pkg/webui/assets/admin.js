// MySQL Group Replication Administration controller (zero-XSS DOM builders)
(() => {
  'use strict';

  const root = document.getElementById('adm-root');
  if (!root) return;

  const $ = (id) => document.getElementById(id);
  const mdb = () => window.MDB || {};
  const common = () => window.MDBCommon || {};
  const lang = () => (mdb().lang === 'fr' ? 'fr' : 'en');
  const SYS_DBS = new Set(['mysql', 'information_schema', 'performance_schema', 'sys']);

  // English default dynamic strings; static HTML defaults are snapshotted in data-en
  const EN = {
    promote: 'Promote', start_gr: 'Start GR', boot_gr: 'Bootstrap GR', stop_gr: 'Stop GR',
    to_multi: 'Switch to Multi-Primary', to_single: 'Switch to Single-Primary',
    p_grp: 'Group', p_flow: 'Flow', p_cons: 'Consistency',
    kill_q: 'Kill Query', kill_c: 'Kill Conn', drop: 'Drop', lock: 'Lock',
    unlock: 'Unlock', tune: 'Tune', locked: 'Locked', sys: 'System',
    active: 'ACTIVE', blocked: 'LOCKED', empty: 'No data available', ro_only: 'Read-only',
    hap_ok: 'HAProxy aligned', hap_bad: 'HAProxy mismatch',
    q_risk: 'Quorum loss risk: force STOP GROUP_REPLICATION with <= 2 online members',
    cfm_prom: 'Promote this secondary node to group PRIMARY?',
    cfm_multi: 'Switch cluster to Multi-Primary mode?',
    cfm_single: 'Switch cluster to Single-Primary mode?',
    cfm_start: 'Start Group Replication on this node?',
    cfm_boot: 'Bootstrap Group Replication on this node? Run only when 0 members are ONLINE.',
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
    tip_boot: 'Bootstrap Group Replication from this node (0 members ONLINE)',
    tip_mode: 'Switch cluster primary topology mode',
    tip_kq: 'Cancel active query on this thread',
    tip_kc: 'Terminate client connection',
    tip_drop_db: 'Drop database on GR primary',
    tip_lock: 'Toggle MySQL account lock',
    tip_drop_u: 'Drop MySQL account on GR primary',
    tip_tune: 'Load variable into Live Tuning form',
    tip_sp: 'Single-Primary mode: one writable PRIMARY member; all other ONLINE members stay read-only',
    tip_mp: 'Multi-Primary mode: all ONLINE members accept writes with distributed conflict certification',
    tip_flow: 'group_replication_flow_control_mode: throttles writers when certification or applier queues lag',
    tip_cons: 'group_replication_consistency: read/write ordering guarantee across cluster members',
    tip_quor: 'ONLINE members participating in Group Replication Paxos quorum (majority required for writes)',
    tip_hap: 'Compares HAProxy mysql_primary UP backend set against ONLINE writable GR PRIMARY members',
    tip_sys_db: 'Protected MySQL system schema — cannot be dropped from the Web UI',
    tip_sys_u: 'Protected MySQL system account — cannot be locked or dropped from the Web UI',
    grant: 'Grant', cfm_grant: 'Grant role?', tip_grant: 'Grant role'
  };

  // Optional French translations for FR language toggle
  const FR = {
    title: 'Administration Group Replication', refresh: 'Actualiser', cancel: 'Annuler', confirm: 'Confirmer',
    t_gr: 'Cluster GR', t_proc: 'Processlist', t_sch: 'Schémas', t_usr: 'Utilisateurs', t_var: 'Variables',
    gr_cfg: 'Configuration GR', gr_mode: 'Mode & Bascule', gr_members: 'Membres Group Replication',
    node: 'Nœud', dbs: 'Bases de données', accts: 'Comptes MySQL', live_tune: 'Réglage à chaud (SET GLOBAL)',
    create_db: 'Créer base', create_usr: 'Créer utilisateur', pass: 'Mot de passe', apply: 'Appliquer SET GLOBAL',
    c_node: 'Nœud', c_role: 'Rôle', c_state: 'État', c_conf: 'Conflits', c_user: 'Utilisateur', c_host: 'Hôte',
    c_time: 'Temps', c_sch: 'Schéma', c_eng: 'Moteur', c_rows: 'Lignes', c_acct: 'Compte', c_val: 'Valeur',
    c_certq: 'File cert.', c_chk: 'Vérifiées', c_appq: 'File applier', c_info: 'Requête',
    c_data: 'Données Mo', c_idx: 'Index Mo', all_pre: 'tous',
    p_grp: 'Groupe', p_flow: 'Flux', p_cons: 'Cohérence',
    ph_db: 'ex: app_db', ph_flt: 'Filtrer variable...',
    h_root: 'Gérez topologie GR, bascule, sessions, schémas, comptes et réglages SET GLOBAL.',
    h_gr: 'Surveillez les files GR, vérifiez HAProxy, promouvez un primaire ou basculez le mode.',
    h_proc: 'Consultez les sessions actives par nœud et interrompez requête ou connexion.',
    h_sch: 'Inspectez bases et tailles de tables ; créez ou supprimez des schémas sur le primaire.',
    h_usr: 'Auditez les comptes MySQL, créez des accès et verrouillez ou supprimez les comptes.',
    h_var: 'Filtrez les variables serveur et appliquez en direct les paramètres SET GLOBAL autorisés.',
    promote: 'Promouvoir', start_gr: 'Démarrer GR', boot_gr: 'Amorcer GR', stop_gr: 'Arrêter GR',
    to_multi: 'Passer en Multi-Primary', to_single: 'Passer en Single-Primary',
    kill_q: 'Tuer requête', kill_c: 'Tuer session',
    drop: 'Supprimer', lock: 'Verrouiller', unlock: 'Déverrouiller', tune: 'Régler',
    locked: 'Verrouillé', sys: 'Système', active: 'ACTIF', blocked: 'VERROUILLÉ',
    empty: 'Aucune donnée disponible', ro_only: 'Lecture seule', hap_ok: 'HAProxy aligné', hap_bad: 'Désalignement HAProxy',
    var_unsup: 'Variables globales et réglage à chaud disponibles uniquement sur MySQL, MariaDB et Percona.',
    q_risk: 'Risque de perte de quorum : forcer arrêt GR avec <= 2 membres en ligne',
    cfm_prom: 'Promouvoir ce secondaire comme PRIMARY du groupe ?',
    cfm_multi: 'Basculer le cluster en mode Multi-Primary ?',
    cfm_single: 'Basculer le cluster en mode Single-Primary ?',
    cfm_start: 'Démarrer Group Replication sur ce nœud ?',
    cfm_boot: 'Amorcer Group Replication sur ce nœud ? Uniquement si 0 membre est ONLINE.',
    cfm_stop: 'Arrêter Group Replication sur ce nœud ?',
    cfm_kill: 'Interrompre la requête ou connexion MySQL sélectionnée ?',
    cfm_drop_db: 'Supprimer définitivement cette base sur le primaire ?',
    cfm_drop_u: 'Supprimer définitivement ce compte MySQL ?',
    cfm_lock_u: 'Modifier le verrouillage de ce compte MySQL ?',
    cfm_var: 'Appliquer ce changement SET GLOBAL en direct ?',
    range: 'Plage autorisée', values: 'Valeurs autorisées', done: 'Action exécutée',
    tip_prom: 'Élire ce secondaire comme PRIMARY du groupe',
    tip_stop: 'Arrêter Group Replication sur ce nœud',
    tip_start: 'Réintégrer ce nœud dans Group Replication',
    tip_boot: 'Amorcer Group Replication depuis ce nœud (0 membre ONLINE)',
    tip_mode: 'Basculer le mode Single/Multi-Primary du cluster',
    tip_kq: 'Annuler la requête SQL active sur ce thread',
    tip_kc: 'Fermer la connexion client MySQL',
    tip_drop_db: 'Supprimer la base sur le primaire GR',
    tip_lock: 'Basculer le verrouillage du compte MySQL',
    tip_drop_u: 'Supprimer ce compte MySQL sur le primaire GR',
    tip_tune: 'Charger cette variable dans le réglage SET GLOBAL',
    tip_sp: 'Mode Single-Primary : un seul PRIMARY en écriture ; les secondaires restent en lecture seule',
    tip_mp: 'Mode Multi-Primary : tous les membres ONLINE acceptent les écritures avec certification',
    tip_flow: 'group_replication_flow_control_mode : régule les écritures si les files GR prennent du retard',
    tip_cons: 'group_replication_consistency : garantie de cohérence lecture/écriture entre membres',
    tip_quor: 'Membres ONLINE participant au quorum Paxos (majorité requise pour écrire)',
    tip_hap: 'Compare les serveurs UP de HAProxy mysql_primary avec les PRIMARY GR ONLINE en écriture',
    tip_sys_db: 'Base système MySQL protégée — suppression bloquée depuis le Web UI',
    tip_sys_u: 'Compte système MySQL protégé — modification bloquée depuis le Web UI',
    grant: 'Accorder', cfm_grant: 'Accorder rôle ?', tip_grant: 'Accorder rôle'
  };

  const t = (k) => (lang() === 'fr' && FR[k]) || EN[k] || k;

  const st = {
    tab: 'gr', env: (mdb().env || ($('adm-env-badge') && $('adm-env-badge').textContent.trim()) || 'innodb'),
    engine: '', isGR: true, isMySQL: true, supportsKill: true, varsSupported: true,
    nodes: [], gr: null, proc: [], schemas: [], selSch: '',
    users: [], vars: [], allow: [], seq: 0, busy: false, pending: null
  };
  st.isGR = (st.env === 'innodb' || st.env === 'innodb97');
  st.isMySQL = st.isGR;
  const isMySQLFam = (e) => /^(mysql|mariadb|percona)$/i.test(String(e || ''));
  const isWriteFam = (e) => isMySQLFam(e) || /^(postgres|yugabytedb|cockroachdb|mongodb)$/i.test(String(e || ''));
  const isVarFam = (e) => isMySQLFam(e) || /^(postgres|yugabytedb|cockroachdb)$/i.test(String(e || ''));
  const PROT_U = new Set(['root', 'repl_user', 'postgres', 'admin', 'yugabyte', 'yugabyte_fdw', 'cockroach', 'nodeadmin', 'repl', 'monitor']);
  const isProtUser = (u) => { const x = String(u || '').trim().toLowerCase(); return PROT_U.has(x) || /^(mysql\.|pg_|yb_|crdb_)/.test(x); };
  const envQ = () => 'env=' + encodeURIComponent(st.env || 'innodb');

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

  function pill(k, v, tip) {
    const p = h('span', 'adm-pill', null, { 'data-tip': tip });
    p.append(h('span', 'adm-pk', k), h('span', 'adm-mono', v));
    return p;
  }

  function tdBadge(cls, txt, tip) {
    const td = document.createElement('td');
    td.append(h('span', 'badge ' + cls, txt, { 'data-tip': tip }));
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

  let loading = 0;
  function syncRefreshBusy() {
    const b = $('adm-refresh');
    if (b) { b.disabled = loading > 0; b.setAttribute('aria-busy', loading > 0 ? 'true' : 'false'); }
  }

  async function load(url, onOk) {
    const seq = ++st.seq, reqEnv = st.env;
    loading++;
    syncRefreshBusy();
    setErr('');
    try {
      const d = await api(url);
      if (seq === st.seq && reqEnv === st.env) onOk(d);
    } catch (e) {
      if (seq === st.seq && reqEnv === st.env) setErr(e.message);
    } finally {
      loading = Math.max(0, loading - 1);
      syncRefreshBusy();
    }
  }

  async function postAct(url, body, reload, refreshMain) {
    const r = await api(url, { method: 'POST', body });
    toast(r.message || t('done'), 'ok');
    if (reload) await reload();
    if (refreshMain && typeof mdb().refreshStatus === 'function') mdb().refreshStatus();
    if (url === '/api/admin/gr/action') {
      setTimeout(() => {
        const sec = $('view-admin');
        if (sec && !sec.hidden && st.tab === 'gr' && !st.busy && loading === 0 && $('adm-confirm').hidden) loadGr();
      }, 2500);
    }
  }

  function switchTab(name, doLoad = true) {
    st.tab = name;
    for (const x of root.querySelectorAll('.adm-tab')) {
      const on = x.dataset.admTab === name;
      x.classList.toggle('is-active', on);
      x.setAttribute('aria-selected', on ? 'true' : 'false');
    }
    for (const p of root.querySelectorAll('.adm-pane')) p.hidden = p.dataset.admPane !== name;
    if (doLoad) loadTab();
  }

  function syncCapabilities() {
    const cw = st.isMySQL || isWriteFam(st.engine), cv = st.isMySQL || isVarFam(st.engine);
    const sh = (id, v) => { if ($(id)) $(id).hidden = !v; };
    const grBtn = root.querySelector('[data-adm-tab="gr"]');
    if (grBtn) grBtn.hidden = !st.isGR;
    const varBtn = root.querySelector('[data-adm-tab="vars"]');
    if (varBtn) varBtn.hidden = !cv;
    if (!st.isGR && st.tab === 'gr') switchTab('proc', false);
    if (!cv && st.tab === 'vars') switchTab('proc', false);
    sh('adm-sch-form', cw); sh('adm-sch-cs', st.isMySQL); sh('adm-usr-card', cw);
    sh('adm-var-split', cv); sh('adm-var-unsup', !cv);
    if ($('adm-sch-name')) $('adm-sch-name').pattern = /^mongodb$/i.test(st.engine) ? '[A-Za-z0-9_\\-]{1,64}' : '[A-Za-z0-9_]{1,64}';
    if ($('adm-u-host')) { $('adm-u-host').required = st.isMySQL; if ($('adm-u-host').parentElement) $('adm-u-host').parentElement.hidden = !st.isMySQL; }
    if ($('adm-u-pass')) $('adm-u-pass').required = !/^cockroachdb$/i.test(st.engine);
    const pre = $('adm-var-pre');
    if (pre) {
      for (const o of pre.options || []) o.hidden = (o.value === 'group_replication') ? !st.isGR : (o.value !== 'all' && !st.isMySQL);
      if (!st.isMySQL) pre.value = 'all';
      else if (!st.isGR && pre.value === 'group_replication') pre.value = 'innodb';
    }
    if ($('adm-tune-form') && $('adm-tune-form').parentElement) $('adm-tune-form').parentElement.hidden = !(st.allow && st.allow.length);
  }

  // Dynamic cluster profile sync across InnoDB and all 32 catalog environments
  function syncEnv(env, ver, eng) {
    if (env) st.env = env;
    if (eng) st.engine = eng;
    st.isMySQL = isMySQLFam(st.engine);
    const lbl = eng ? (eng === 'mysql' ? 'MySQL' : eng.toUpperCase()) : 'MySQL';
    $('adm-env-badge').textContent = [st.env || env, ver ? (lbl + ' ' + ver) : (eng ? lbl : '')].filter(Boolean).join(' · ');
    syncCapabilities();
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

  function onEnvChanged(envId, status) {
    const next = envId || (status && status.env) || '';
    if (!next) return;
    const changed = next !== st.env;
    if (changed) {
      st.seq++;
      st.gr = null; st.proc = []; st.schemas = []; st.users = []; st.vars = []; st.allow = []; st.nodes = []; st.selSch = ''; st.varsSupported = true;
      for (const sel of root.querySelectorAll('.adm-nsel')) sel.replaceChildren();
      for (const id of ['adm-gr-pills', 'adm-gr-mode', 'adm-gr-body', 'adm-proc-body', 'adm-sch-body', 'adm-tbl-body', 'adm-usr-body', 'adm-var-body', 'adm-tune-name']) {
        if ($(id)) $(id).replaceChildren();
      }
      for (const id of ['adm-gr-cnt', 'adm-proc-cnt', 'adm-sch-cnt', 'adm-usr-cnt', 'adm-var-cnt']) {
        if ($(id)) $(id).textContent = '0';
      }
      if ($('adm-gr-warn')) $('adm-gr-warn').hidden = true;
      closeConfirm();
      setErr('');
    }
    st.env = next;
    if (status) {
      st.engine = status.engine || st.engine;
      st.isGR = !!status.supports_gr_admin;
    } else if (changed) {
      st.isGR = (next === 'innodb' || next === 'innodb97');
      st.engine = st.isGR ? 'mysql' : '';
    }
    st.isMySQL = status ? isMySQLFam(st.engine) : (st.isGR || isMySQLFam(st.engine));
    st.supportsKill = (status && typeof status.supports_kill === 'boolean') ? status.supports_kill : (st.isMySQL || /^(postgres|yugabytedb|mongodb)$/i.test(st.engine));
    syncEnv(st.env, status && status.engine_version, status && status.engine);
    const hadNodes = st.nodes.length > 0;
    if (status && Array.isArray(status.nodes) && status.nodes.length) syncNodes(status.nodes);
    const sec = $('view-admin');
    if ((changed || (!hadNodes && st.nodes.length > 0)) && sec && !sec.hidden) loadTab();
  }

  function applyStatus(s) {
    if (!s) return;
    const changed = st.env && s.env && st.env !== s.env;
    onEnvChanged(s.env, s);
    if (!changed) {
      const sec = $('view-admin');
      if (sec && !sec.hidden && st.tab === 'gr' && st.isGR && !st.busy && loading === 0 && $('adm-confirm').hidden) loadGr();
    }
  }

  function applyLang() {
    const fr = lang() === 'fr';
    if (typeof common().applyI18nAttrs === 'function') {
      common().applyI18nAttrs(root, 'data-ai18n', 'data-ai18n-ph', FR, fr);
    } else {
      for (const el of root.querySelectorAll('[data-ai18n]')) {
        if (el.dataset.en === undefined) el.dataset.en = el.textContent;
        el.textContent = fr ? (FR[el.dataset.ai18n] || el.dataset.en) : el.dataset.en;
      }
      for (const el of root.querySelectorAll('[data-ai18n-ph]')) {
        if (el.dataset.enPh === undefined) el.dataset.enPh = el.placeholder;
        el.placeholder = fr ? (FR[el.dataset.ai18nPh] || el.dataset.enPh) : el.dataset.enPh;
      }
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

  // Tab 1: GR Cluster & Failover
  const loadGr = () => {
    if (!st.isGR) return Promise.resolve();
    return load('/api/admin/gr/details?' + envQ(), (d) => {
      st.gr = d;
      syncEnv(d.env, d.engine_version, d.engine);
      if (!st.nodes.length && Array.isArray(d.members)) syncNodes(d.members);
      renderGr();
    });
  };

  function promptStopGr(m, errMsg) {
    const low = !!(errMsg || (st.gr && st.gr.online_members <= 2));
    askConfirm({
      title: t('stop_gr') + ' · ' + m.id, msg: t('cfm_stop'),
      qMsg: low ? (errMsg || t('q_risk')) : '', reqForce: low,
      run: async (force) => {
        try {
          await postAct('/api/admin/gr/action', { env: st.env, action: 'stop_gr', target: m.id, confirm: true, force: !!force }, loadGr, true);
          return false;
        } catch (e) {
          if (e.status === 409 && e.data && e.data.quorum_warning) {
            promptStopGr(m, e.data.error || t('q_risk'));
            return true;
          }
          throw e;
        }
      }
    });
  }

  function renderGr() {
    const d = st.gr;
    if (!d) return;
    const members = d.members || [];
    $('adm-gr-cnt').textContent = String(members.length);

    const qCls = d.online_members >= 3 ? 'grn' : (d.online_members === 2 ? 'amb' : 'red');
    const hapTxt = d.haproxy_primary_match
      ? (t('hap_ok') + ': ' + (d.haproxy_primary || d.primary_host || '-'))
      : (t('hap_bad') + ': ' + (d.haproxy_primary || '?') + ' != ' + (d.primary_host || '?'));
    $('adm-gr-pills').replaceChildren(
      pill(t('p_grp'), shortId(d.group_name), 'group_replication_group_name UUID: ' + (d.group_name || '-')),
      h('span', 'badge ' + (d.single_primary_mode ? 'cyan' : 'amb'), d.single_primary_mode ? 'SINGLE-PRIMARY' : 'MULTI-PRIMARY', { 'data-tip': t(d.single_primary_mode ? 'tip_sp' : 'tip_mp') }),
      pill(t('p_flow'), d.flow_control_mode || '-', t('tip_flow')),
      pill(t('p_cons'), d.consistency || '-', t('tip_cons')),
      h('span', 'badge ' + qCls + ' adm-num', d.online_members + '/' + members.length + ' ONLINE', { 'data-tip': t('tip_quor') }),
      h('span', 'badge ' + (d.haproxy_primary_match ? 'grn' : 'amb'), hapTxt, { 'data-tip': t('tip_hap') })
    );
    const warn = $('adm-gr-warn');
    warn.textContent = d.warning || (!d.haproxy_primary_match ? hapTxt : '');
    warn.hidden = !warn.textContent;

    const modeBox = $('adm-gr-mode');
    if (d.single_primary_mode) {
      modeBox.replaceChildren(btn('pri', t('to_multi'), () => askConfirm({
        title: t('to_multi'), msg: t('cfm_multi'),
        run: () => postAct('/api/admin/gr/action', { env: st.env, action: 'mode_multi_primary', confirm: true }, loadGr, true)
      }), t('tip_mode')));
    } else {
      const sel = h('select', 'sel', null, { 'data-tip': 'Select which ONLINE member becomes the sole PRIMARY in Single-Primary mode' });
      for (const m of members.filter((x) => x.member_state === 'ONLINE' && x.member_id)) {
        sel.append(h('option', '', m.id, { value: m.member_id }));
      }
      modeBox.replaceChildren(sel, btn('pri', t('to_single'), () => askConfirm({
        title: t('to_single'), msg: t('cfm_single'),
        run: () => postAct('/api/admin/gr/action', { env: st.env, action: 'mode_single_primary', member_uuid: sel.value || '', confirm: true }, loadGr, true)
      }), t('tip_mode')));
    }

    renderRows($('adm-gr-body'), 10, members, (m) => {
      const tr = document.createElement('tr');
      const stCls = m.member_state === 'ONLINE' ? 'grn' : (m.member_state === 'RECOVERING' ? 'amb' : 'red');
      const roTxt = m.super_read_only ? 'SRO' : (m.read_only ? 'RO' : 'RW');
      const roleTip = m.member_role === 'PRIMARY' ? 'Group Replication PRIMARY: accepts read-write transactions' : 'Group Replication SECONDARY: applies replicated transactions (read-only)';
      const stateTip = m.member_state === 'ONLINE' ? 'ONLINE: synchronized member participating in cluster quorum' : (m.member_state === 'RECOVERING' ? 'RECOVERING: catching up transactions from a donor' : 'OFFLINE/ERROR: excluded from quorum and HAProxy routing');
      const roTip = roTxt === 'RW' ? 'Writable (read_only=OFF, super_read_only=OFF)' : (roTxt === 'SRO' ? 'Super Read-Only (super_read_only=ON): blocks all writes including SUPER' : 'Read-Only (read_only=ON): blocks non-SUPER writes');
      const act = document.createElement('td');
      const wrap = h('div', 'adm-row');
      if (d.single_primary_mode && m.member_state === 'ONLINE' && m.member_role !== 'PRIMARY' && m.member_id) {
        wrap.append(btn('pri', t('promote'), () => askConfirm({
          title: t('promote') + ' · ' + m.id, msg: t('cfm_prom'),
          run: () => postAct('/api/admin/gr/action', { env: st.env, action: 'switch_primary', target: m.id, member_uuid: m.member_id, confirm: true }, loadGr, true)
        }), t('tip_prom')));
      }
      if (m.member_state === 'ONLINE' || m.member_state === 'RECOVERING') {
        wrap.append(btn('adm-danger', t('stop_gr'), () => promptStopGr(m), t('tip_stop')));
      } else if (d.online_members === 0) {
        wrap.append(btn('pri', t('boot_gr'), () => askConfirm({
          title: t('boot_gr') + ' · ' + m.id, msg: t('cfm_boot'),
          run: () => postAct('/api/admin/gr/action', { env: st.env, action: 'start_gr', target: m.id, bootstrap: true, confirm: true }, loadGr, true)
        }), t('tip_boot')));
      } else {
        wrap.append(btn('', t('start_gr'), () => askConfirm({
          title: t('start_gr') + ' · ' + m.id, msg: t('cfm_start'),
          run: () => postAct('/api/admin/gr/action', { env: st.env, action: 'start_gr', target: m.id, confirm: true }, loadGr, true)
        }), t('tip_start')));
      }
      act.append(wrap);
      tr.append(
        h('td', 'adm-mono', m.member_host || m.id, m.member_version ? { 'data-tip': 'MySQL ' + m.member_version } : null),
        h('td', 'adm-mono', shortId(m.member_id), m.member_id ? { 'data-tip': 'server_uuid: ' + m.member_id } : null),
        tdBadge(m.member_role === 'PRIMARY' ? 'cyan' : 'mut', m.member_role || '-', roleTip),
        tdBadge(stCls, m.member_state || 'OFFLINE', stateTip),
        tdBadge(roTxt === 'RW' ? 'grn' : 'mut', roTxt, roTip),
        h('td', 'num', fmtInt(m.tx_in_queue), { 'data-tip': 'tx_in_queue: local transactions waiting for certification' }),
        h('td', 'num', fmtInt(m.tx_checked), { 'data-tip': 'tx_checked: certified transactions' + (m.tx_rows_validating ? ' (certification DB rows: ' + m.tx_rows_validating + ')' : '') }),
        h('td', 'num' + (m.conflicts_detected > 0 ? ' adm-hi' : ''), fmtInt(m.conflicts_detected), { 'data-tip': 'conflicts_detected: transactions rolled back due to write-set conflict' }),
        h('td', 'num', fmtInt(m.remote_applier_queue), { 'data-tip': 'remote_applier_queue: remote certified transactions waiting to apply' }),
        act
      );
      return tr;
    });
  }
  loaders.gr = loadGr;
  renderers.gr = renderGr;

  // Tab 2: Processlist & Sessions
  function loadProc() {
    const target = $('adm-proc-node').value;
    const q = '?' + envQ() + (target ? '&target=' + encodeURIComponent(target) : '');
    return load('/api/admin/processlist' + q, (d) => {
      st.proc = d.threads || [];
      st.supportsKill = d.supports_kill !== false;
      if (d.engine) syncEnv(d.env, '', d.engine);
      if (!st.nodes.length && (d.target || d.container)) syncNodes([d.target || d.container]);
      renderProc();
    });
  }

  function renderProc() {
    if (st.tab !== 'proc') return;
    const target = $('adm-proc-node').value || (st.nodes && st.nodes[0]) || '';
    $('adm-proc-cnt').textContent = String(st.proc.length);
    renderRows($('adm-proc-body'), 9, st.proc, (p) => {
      const tr = document.createElement('tr');
      const act = document.createElement('td');
      if (st.supportsKill) {
        const wrap = h('div', 'adm-row');
        wrap.append(
          btn('', t('kill_q'), () => askConfirm({
            title: t('kill_q') + ' #' + p.id, msg: t('cfm_kill') + ' (' + target + ')',
            run: () => postAct('/api/admin/kill', { env: st.env, target, thread_id: p.id, pid: p.id, mode: 'query' }, loadProc)
          }), t('tip_kq')),
          btn('adm-danger', t('kill_c'), () => askConfirm({
            title: t('kill_c') + ' #' + p.id, msg: t('cfm_kill') + ' (' + target + ')',
            run: () => postAct('/api/admin/kill', { env: st.env, target, thread_id: p.id, pid: p.id, mode: 'connection' }, loadProc)
          }), t('tip_kc'))
        );
        act.append(wrap);
      } else {
        act.append(h('span', 'badge mut', t('ro_only')));
      }
      tr.append(
        h('td', 'num adm-mono', p.id), h('td', 'adm-mono', p.user || '-'),
        h('td', 'adm-mono', p.host || '-', p.host ? { 'data-tip': p.host } : null),
        h('td', 'adm-mono', p.db || '-'), h('td', '', p.command || '-'), h('td', 'num', (p.time || 0) + 's'),
        h('td', '', p.state || '-', p.state ? { 'data-tip': p.state } : null),
        h('td', 'adm-sql', p.info || '-', p.info ? { 'data-tip': p.info } : null), act
      );
      return tr;
    });
  }
  loaders.proc = loadProc;
  renderers.proc = renderProc;
  $('adm-proc-node').addEventListener('change', loadProc);

  // Tab 3: Schemas & Tables
  function loadSchemas() {
    const target = $('adm-sch-node').value;
    const q = '?' + envQ() + (target ? '&target=' + encodeURIComponent(target) : '');
    return load('/api/admin/schemas' + q, (d) => {
      st.schemas = d.schemas || [];
      if (d.engine) syncEnv(d.env, '', d.engine);
      if (!st.nodes.length && (d.target || d.container)) syncNodes([d.target || d.container]);
      const dlFrag = document.createDocumentFragment();
      dlFrag.append(h('option', '', '', { value: '*' }));
      for (const s of st.schemas.filter((x) => !x.system && !SYS_DBS.has(x.name))) {
        dlFrag.append(h('option', '', '', { value: s.name }));
      }
      $('adm-sch-dl').replaceChildren(dlFrag);
      if (!st.schemas.some((x) => x.name === st.selSch)) {
        const first = st.schemas.find((x) => !x.system && !SYS_DBS.has(x.name)) || st.schemas[0];
        st.selSch = first ? first.name : '';
      }
      renderSchemas();
    });
  }

  function renderSchemas() {
    if (st.tab !== 'schemas') return;
    $('adm-sch-cnt').textContent = String(st.schemas.length);
    renderRows($('adm-sch-body'), 5, st.schemas, (s) => {
      const isSys = !!(s.system || SYS_DBS.has(s.name));
      const tr = h('tr', 'adm-click' + (s.name === st.selSch ? ' adm-sel-row' : ''));
      tr.addEventListener('click', () => { st.selSch = s.name; renderSchemas(); });
      const tdN = document.createElement('td');
      tdN.append(h('span', 'adm-mono', s.name, s.charset ? { 'data-tip': 'Default charset: ' + s.charset } : null));
      if (isSys) tdN.append(' ', h('span', 'badge mut', 'SYS', { 'data-tip': t('tip_sys_db') }));
      const act = document.createElement('td');
      if (isSys || !(st.isMySQL || isWriteFam(st.engine))) {
        act.append(h('span', 'badge mut', isSys ? t('locked') : t('ro_only'), isSys ? { 'data-tip': t('tip_sys_db') } : null));
      } else {
        act.append(btn('adm-danger', t('drop'), (ev) => {
          ev.stopPropagation();
          askConfirm({
            title: t('drop') + ' · ' + s.name, msg: t('cfm_drop_db'),
            run: () => postAct('/api/admin/schemas', { env: st.env, target: $('adm-sch-node').value, action: 'drop', name: s.name, confirm: true }, loadSchemas, true)
          });
        }, t('tip_drop_db')));
      }
      tr.append(tdN, h('td', 'num', fmtInt(s.table_count)), h('td', 'num', fmtMB(s.data_mb)), h('td', 'num', fmtMB(s.index_mb)), act);
      return tr;
    });
    const cur = st.schemas.find((x) => x.name === st.selSch);
    const tables = (cur && cur.tables) || [];
    $('adm-tbl-title').textContent = cur ? ('Tables · ' + cur.name) : 'Tables';
    $('adm-tbl-cnt').textContent = String(tables.length);
    renderRows($('adm-tbl-body'), 5, tables, (tb) => {
      const tr = document.createElement('tr');
      tr.append(
        h('td', 'adm-mono', tb.name), h('td', '', tb.engine || '-'),
        h('td', 'num', fmtInt(tb.rows)), h('td', 'num', fmtMB(tb.data_mb)), h('td', 'num', fmtMB(tb.index_mb))
      );
      return tr;
    });
  }
  loaders.schemas = loadSchemas;
  renderers.schemas = renderSchemas;
  $('adm-sch-node').addEventListener('change', loadSchemas);
  $('adm-sch-form').addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const inp = $('adm-sch-name');
    const name = inp.value.trim();
    if (!name || st.busy) return;
    st.busy = true;
    setErr('');
    try {
      st.selSch = name;
      await postAct('/api/admin/schemas', { env: st.env, target: $('adm-sch-node').value, action: 'create', name, charset: $('adm-sch-cs').value, confirm: true }, loadSchemas, true);
      inp.value = '';
    } catch (e) { setErr(e.message); toast(e.message, 'err'); } finally { st.busy = false; }
  });

  // Tab 4: Users & Privileges
  function loadUsers() {
    const target = $('adm-usr-node').value;
    const q = '?' + envQ() + (target ? '&target=' + encodeURIComponent(target) : '');
    return load('/api/admin/users' + q, (d) => {
      st.users = d.users || [];
      if (d.engine) syncEnv(d.env, '', d.engine);
      if (!st.nodes.length && (d.target || d.container)) syncNodes([d.target || d.container]);
      renderUsers();
    });
  }

  function renderUsers() {
    if (st.tab !== 'users') return;
    $('adm-usr-cnt').textContent = String(st.users.length);
    renderRows($('adm-usr-body'), 5, st.users, (u) => {
      const tr = document.createElement('tr');
      const prot = !!(u.protected || isProtUser(u.user));
      const act = document.createElement('td');
      if (prot || !(st.isMySQL || isWriteFam(st.engine))) {
        act.append(h('span', 'badge mut', prot ? t('sys') : t('ro_only'), prot ? { 'data-tip': t('tip_sys_u') } : null));
      } else {
        const nextAct = u.account_locked ? 'unlock' : 'lock';
        const wrap = h('div', 'adm-row');
        wrap.append(
          st.isMySQL ? btn('', t(nextAct), () => askConfirm({
            title: t(nextAct) + ' · ' + u.user + '@' + u.host, msg: t('cfm_lock_u'),
            run: () => postAct('/api/admin/users', { env: st.env, target: $('adm-usr-node').value, action: nextAct, user: u.user, host: u.host, confirm: true }, loadUsers)
          }), t('tip_lock')) : btn('', t('grant'), () => askConfirm({ title: t('grant') + ' · ' + u.user, msg: t('cfm_grant'), run: () => postAct('/api/admin/users', { env: st.env, target: $('adm-usr-node').value, action: 'grant', user: u.user, role: $('adm-u-role').value, schema: $('adm-u-sch').value.trim() || '*' }, loadUsers) }), t('tip_grant')),
          btn('adm-danger', t('drop'), () => askConfirm({
            title: t('drop') + ' · ' + u.user + '@' + u.host, msg: t('cfm_drop_u'),
            run: () => postAct('/api/admin/users', { env: st.env, target: $('adm-usr-node').value, action: 'drop', user: u.user, host: u.host, confirm: true }, loadUsers)
          }), t('tip_drop_u'))
        );
        act.append(wrap);
      }
      tr.append(
        h('td', 'adm-mono', u.host ? (u.user + '@' + u.host) : u.user), h('td', 'adm-mono', u.plugin || '-'),
        tdBadge(u.account_locked ? 'amb' : 'grn', u.account_locked ? t('blocked') : t('active'), u.account_locked ? 'Account login is locked' : 'Account is active and permitted to authenticate'),
        h('td', 'adm-mono', u.ssl_type || 'ANY', { 'data-tip': u.ssl_type ? 'Required TLS policy: ' + u.ssl_type : 'No account-level TLS restriction (server TLS may still apply)' }), act
      );
      return tr;
    });
  }
  loaders.users = loadUsers;
  renderers.users = renderUsers;
  $('adm-usr-node').addEventListener('change', loadUsers);
  $('adm-usr-form').addEventListener('submit', async (ev) => {
    ev.preventDefault();
    if (st.busy) return;
    st.busy = true;
    setErr('');
    try {
      await postAct('/api/admin/users', {
        env: st.env, target: $('adm-usr-node').value, action: 'create', user: $('adm-u-name').value.trim(), host: $('adm-u-host').value.trim() || '%',
        password: $('adm-u-pass').value, role: $('adm-u-role').value, schema: $('adm-u-sch').value.trim() || '*', confirm: true
      }, loadUsers);
      $('adm-u-pass').value = '';
      $('adm-u-name').value = '';
    } catch (e) { setErr(e.message); toast(e.message, 'err'); } finally { st.busy = false; }
  });

  // Tab 5: Variables & Live Tuning
  function loadVars() {
    if (!st.isMySQL && !isVarFam(st.engine)) { st.varsSupported = false; st.allow = []; syncCapabilities(); renderVars(); return Promise.resolve(); }
    const target = $('adm-var-node').value;
    const q = '?' + envQ() + '&prefix=' + encodeURIComponent($('adm-var-pre').value) + (target ? '&target=' + encodeURIComponent(target) : '');
    return load('/api/admin/variables' + q, (d) => {
      st.varsSupported = d.supported !== false;
      if (d.engine) syncEnv(d.env, '', d.engine);
      if (!st.varsSupported) { st.vars = []; st.allow = []; syncCapabilities(); renderVars(); return; }
      st.vars = d.variables || [];
      if (!st.nodes.length && d.target) syncNodes([d.target]);
      st.allow = d.allowlist || d.tunable || [];
      if ($('adm-tune-name')) $('adm-tune-name').replaceChildren();
      if (st.allow.length) {
        const sel = $('adm-tune-name');
        const prev = sel.value;
        const frag = document.createDocumentFragment();
        for (const a of st.allow) frag.append(h('option', '', a.name, { value: a.name }));
        sel.replaceChildren(frag);
        sel.value = st.allow.some((a) => a.name === prev) ? prev : st.allow[0].name;
      }
      syncCapabilities();
      renderVars();
      renderTuneInput();
    });
  }

  function renderTuneInput(overrideVal) {
    const name = $('adm-tune-name').value;
    const spec = st.allow.find((a) => a.name === name);
    const wrap = $('adm-tune-wrap');
    const hint = $('adm-tune-hint');
    if (!spec) { wrap.replaceChildren(); hint.textContent = ''; return; }
    const cur = st.vars.find((v) => v.name === name);
    const val = overrideVal !== undefined ? String(overrideVal) : (cur ? String(cur.value) : '');
    if (spec.type === 'enum' && Array.isArray(spec.values)) {
      const s = h('select', 'sel', null, { id: 'adm-tune-val', required: 'required' });
      for (const v of spec.values) s.append(h('option', '', v, { value: v }));
      if (spec.values.includes(val)) s.value = val;
      wrap.replaceChildren(s);
      hint.textContent = t('values') + ': ' + spec.values.join(', ');
    } else {
      wrap.replaceChildren(h('input', 'inp', null, {
        id: 'adm-tune-val', type: 'number', required: 'required',
        min: spec.min, max: spec.max, value: val, placeholder: spec.min + '..' + spec.max
      }));
      hint.textContent = t('range') + ': ' + spec.min + ' .. ' + spec.max;
    }
  }

  function renderVars() {
    if (st.tab !== 'vars') return;
    const sup = (st.isMySQL || isVarFam(st.engine)) && st.varsSupported !== false;
    if ($('adm-var-split')) $('adm-var-split').hidden = !sup;
    if ($('adm-var-unsup')) $('adm-var-unsup').hidden = sup;
    if (!sup) return;
    const q = $('adm-var-q').value.trim().toLowerCase();
    const rows = q ? st.vars.filter((v) => v.name.toLowerCase().includes(q) || String(v.value).toLowerCase().includes(q)) : st.vars;
    $('adm-var-cnt').textContent = String(rows.length);
    renderRows($('adm-var-body'), 3, rows, (v) => {
      const tr = document.createElement('tr');
      const act = document.createElement('td');
      if (v.tunable || st.allow.some((a) => a.name === v.name)) {
        act.append(btn('pri', t('tune'), () => {
          $('adm-tune-name').value = v.name;
          renderTuneInput(v.value);
          const inp = $('adm-tune-val');
          if (inp) inp.focus();
        }, t('tip_tune')));
      }
      tr.append(h('td', 'adm-mono', v.name), h('td', 'adm-sql', v.value, v.value ? { 'data-tip': String(v.value) } : null), act);
      return tr;
    });
  }
  loaders.vars = loadVars;
  renderers.vars = () => { if (st.tab === 'vars') { renderVars(); renderTuneInput(); } };
  $('adm-var-node').addEventListener('change', loadVars);
  $('adm-var-pre').addEventListener('change', loadVars);
  $('adm-var-q').addEventListener('input', renderVars);
  $('adm-tune-name').addEventListener('change', () => renderTuneInput());
  $('adm-tune-form').addEventListener('submit', (ev) => {
    ev.preventDefault();
    const target = $('adm-var-node').value;
    const name = $('adm-tune-name').value;
    const valEl = $('adm-tune-val');
    if (!target || !name || !valEl) return;
    const value = String(valEl.value).trim();
    askConfirm({
      title: 'SET GLOBAL ' + name, msg: t('cfm_var') + ' [' + target + ': ' + name + ' = ' + value + ']',
      run: async () => {
        await postAct('/api/admin/variables', { env: st.env, target, name, value }, loadVars);
        if (st.isGR && name.startsWith('group_replication')) await loadGr();
      }
    });
  });

  async function loadTab() {
    closeConfirm();
    syncCapabilities();
    if (st.isGR && st.tab !== 'gr' && !st.nodes.length && loaders.gr) await loaders.gr();
    return loaders[st.tab] && loaders[st.tab]();
  }

  for (const b of root.querySelectorAll('.adm-tab')) {
    b.addEventListener('click', () => switchTab(b.dataset.admTab, true));
  }
  $('adm-refresh').addEventListener('click', loadTab);

  window.addEventListener('mdb:lang', applyLang);
  window.addEventListener('mdb:status', (e) => applyStatus(e.detail && e.detail.status));
  window.addEventListener('mdb:env-change', (e) => onEnvChanged(e.detail && e.detail.env, e.detail && e.detail.status));
  window.addEventListener('mdb:solution', (e) => { if (e.detail && e.detail.env) onEnvChanged(e.detail.env, null); });
  window.addEventListener('mdb:view', (e) => { if (e.detail && e.detail.view === 'admin') loadTab(); });

  syncEnv(st.env, '', st.isGR ? 'mysql' : '');
  applyStatus(mdb().status);
  applyLang();
  const sec = $('view-admin');
  if (sec && !sec.hidden) loadTab();
})();

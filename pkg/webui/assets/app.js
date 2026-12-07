// Cyber-Bento frontend controller for MDB Web UI (MySQL 8.4/9.7 & Multi-DB shell).
(() => {
  'use strict';

  // French overrides for static HTML [data-i18n] nodes (English is the default).
  const FR_STATIC = {
    title: 'Console Multi-DB', navOver: "Vue d'ensemble", navWb: 'SQL',
    navDs: 'Bases test_db', navAdm: 'Admin GR', navCat: 'Solutions', navOps: 'Ops & Proxies',
    auto: 'Auto 5s', ref: 'Actualiser', pKick: 'ROUTAGE PROXY', pBks: 'Backends & Sondes',
    cPrx: 'Proxy', cSrv: 'Serveur', cSt: 'État', cChk: 'Check', cSes: 'Sess', cTrf: 'Trafic',
    wKick: 'WORKBENCH SQL MULTI-NŒUDS', wTitle: 'Console SQL par cible', run: 'Exécuter',
    hist: "Historique de l'onglet", dKick: 'JEUX DE DONNÉES TEST_DB', dTitle: 'Injecteur de bases',
    hOver: 'Santé HAProxy en direct et télémétrie Group Replication (rôle, lecture seule, TLS, connexions, GTID).',
    hWb: 'Chaque onglet cible indépendamment un nœud MySQL ou HAProxy avec son propre SQL, schéma, résultat et historique.',
    hDs: 'Injectez une base test_db sur le nœud primaire et vérifiez sa réplication Group Replication sur tous les nœuds.'
  };

  const DS_DESC_FR = {
    sakila: 'Base location DVD (~3,4 Mo, 16 tables InnoDB)',
    employees: 'Base RH (~172 Mo, 300k employés, 2,84M salaires)',
    employees_partitioned: 'Base RH partitionnée (RANGE COLUMNS)',
    employees_objects: 'Routines et vues complémentaires pour employees',
    pg_employees: 'Portage PostgreSQL de la base RH employees',
    sirene: 'Référentiel synthétique d’entreprises françaises (3NF)'
  };

  // Dynamic strings indexed as [English, French].
  const DYN = {
    noBk: ['No HAProxy CSV telemetry.', 'Aucune donnée HAProxy CSV.'],
    noProxy: ['No reverse proxy (direct node access).', 'Aucun proxy inverse (accès direct aux nœuds).'],
    dsUnsup: ['Dataset injection is supported for MySQL, MariaDB, Percona, and PostgreSQL.', 'L’injection test_db est supportée sur MySQL, MariaDB, Percona et PostgreSQL.'],
    noNodes: ['No active cluster nodes. Start an environment in Solutions.', 'Aucun nœud actif. Démarrez une solution dans Solutions.'],
    openSol: ['Open Solutions', 'Ouvrir Solutions'],
    helpOn: ['Help: ON', 'Aide: ON'],
    helpOff: ['Help: OFF', 'Aide: OFF'],
    diagGrOff: ['Server UP (direct port :{p}) — GR {s}, not reachable via HAProxy frontend', 'Serveur UP (port direct :{p}) — GR {s}, non joignable via le frontend HAProxy'],
    diagExcl: ['Server UP (direct port :{p}) — excluded by HAProxy frontend health check', 'Serveur UP (port direct :{p}) — exclu par le contrôle de santé HAProxy'],
    diagStale: ['Server UP (direct port :{p}) — GR {s} while still marked UP in HAProxy', 'Serveur UP (port direct :{p}) — GR {s} mais encore UP dans HAProxy']
  };

  const lsGet = (k) => { try { return localStorage.getItem(k); } catch { return null; } };
  const lsSet = (k, v) => { try { localStorage.setItem(k, v); } catch {} };

  const st = {
    lang: lsGet('mdb_lang') === 'fr' ? 'fr' : 'en',
    help: lsGet('mdb_help') !== '0',
    env: '', sols: [],
    view: 'overview', auto: true, status: null, ds: null, dbSig: '',
    tab: '', tabs: {}, job: null, jobId: null, busy: false, seq: 0, dsSeq: 0, poll: null, jpoll: null
  };

  const $ = (id) => document.getElementById(id);
  st.env = ($('env-pill') && $('env-pill').textContent.trim()) || '';
  const el = (tag, cls, txt, kids) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (txt != null) n.textContent = txt;
    if (kids) n.append(...kids);
    return n;
  };
  const L = (en, fr) => (st.lang === 'fr' ? fr : en);
  const t = (k) => (DYN[k] ? DYN[k][st.lang === 'fr' ? 1 : 0] : (st.lang === 'fr' && FR_STATIC[k]) || k);
  const esc = (v) => String(v == null ? '' : v).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const tipAttr = (txt) => (txt ? ` data-tip="${esc(txt)}"` : '');
  const bdg = (c, s, tip) => `<span class="badge ${c}"${tipAttr(tip)}>${esc(s)}</span>`;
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

  const FR_TIP = {
    'Switch active database environment': 'Changer d’environnement de base actif',
    'Active database cluster environment profile (e.g. innodb for MySQL 8.4, innodb97 for MySQL 9.7)': 'Profil d’environnement actif (ex. innodb MySQL 8.4, innodb97 MySQL 9.7)',
    'Active database engine release or MDB CLI version': 'Version active du moteur ou de la CLI MDB',
    'ONLINE Group Replication members out of total configured cluster nodes': 'Membres Group Replication EN LIGNE sur le total configuré',
    'Live HAProxy and cluster node telemetry': 'Télémétrie HAProxy et nœuds du cluster en direct',
    'Run SQL per node or proxy endpoint': 'Exécuter du SQL par nœud ou point d’accès proxy',
    'Load test_db datasets and verify replication': 'Charger les jeux test_db et vérifier la réplication',
    'Group Replication failover, sessions, schemas, users, tuning': 'Bascule Group Replication, sessions, schémas, utilisateurs, réglages',
    'Start, stop, and manage all 32 database solutions': 'Démarrer, stopper et piloter les 32 solutions SGBD',
    'Backups, client access commands, and proxy inspector': 'Sauvegardes, commandes client et inspecteur de proxies',
    'Timestamp of the last successful /api/status telemetry refresh': 'Horodatage de la dernière télémétrie /api/status',
    'Toggle automatic 5-second telemetry polling': 'Activer/couper le rafraîchissement auto toutes les 5s',
    'Refresh cluster and dataset telemetry now': 'Actualiser la télémétrie cluster et bases maintenant',
    'Show or hide contextual help text and explanatory tooltips across all views': 'Afficher ou masquer les textes d’aide et infobulles',
    'Switch interface language to English': 'Basculer l’interface en anglais',
    'Switch interface language to French (Français)': 'Basculer l’interface en français',
    'HAProxy container routing RW and RO traffic to healthy Group Replication nodes': 'Conteneur HAProxy routant RW et RO vers les nœuds GR sains',
    'Docker container runtime state of the HAProxy load balancer': 'État runtime Docker du répartiteur HAProxy',
    'Open native HAProxy HTML statistics dashboard via backend proxy bridge': 'Ouvrir les stats HTML natives HAProxy via le pont backend',
    'HAProxy backend pool (mysql_primary for RW writes, mysql_secondaries for RO reads)': 'Pool backend HAProxy (mysql_primary RW, mysql_secondaries RO)',
    'Target MySQL backend server name inside the HAProxy pool': 'Nom du serveur MySQL cible dans le pool HAProxy',
    'HAProxy routing state: UP receives frontend traffic, DOWN is excluded by health checks': 'État HAProxy : UP reçoit le trafic, DOWN est exclu par les sondes',
    'Last HAProxy health check code (L7OK=200 OK, L7STS=503 excluded, L4OK=TCP open) and probe latency': 'Dernier code sonde HAProxy (L7OK=200, L7STS=503 exclu, L4OK=TCP) et latence',
    'Current active sessions / total cumulative sessions routed to this backend server': 'Sessions actives / total cumulé routé vers ce serveur backend',
    'Total bytes received from (↓) and sent to (↑) this backend server': 'Octets reçus (↓) et envoyés (↑) par ce serveur backend',
    'Active current sessions / peak concurrent sessions (total cumulative connections)': 'Sessions actives / pic simultané (total cumulé)',
    'Bytes received from clients (↓) and sent back to clients (↑)': 'Octets reçus des clients (↓) et renvoyés (↑)',
    'Target MySQL backend container inside this HAProxy pool': 'Conteneur MySQL cible dans ce pool HAProxy',
    'Active current sessions / total cumulative sessions handled by this backend': 'Sessions actives / total cumulé traité par ce backend',
    'Bytes received from (↓) and sent to (↑) this backend server': 'Octets reçus de (↓) et envoyés vers (↑) ce serveur',
    'MySQL daemon (mysqld) is running and directly reachable on its host port': 'Le démon MySQL (mysqld) est actif et joignable sur son port hôte',
    'MySQL daemon is unreachable or its Docker container is stopped': 'Démon MySQL injoignable ou conteneur Docker arrêté',
    'Group Replication PRIMARY: accepts read-write transactions and replicates them to peers': 'PRIMARY GR : accepte les écritures et les réplique vers les pairs',
    'Group Replication SECONDARY: applies replicated transactions and serves read-only queries': 'SECONDARY GR : applique les transactions et sert les lectures',
    'Not currently assigned a Group Replication role (standalone or detached from the group)': 'Aucun rôle GR assigné (autonome ou détaché du groupe)',
    'Group Replication member is ONLINE, synchronized, and participating in cluster quorum': 'Membre GR EN LIGNE, synchronisé et participant au quorum',
    'Member is rejoining Group Replication and catching up missing transactions from a donor': 'Membre en récupération rejoignant GR depuis un donneur',
    'Group Replication stopped due to an applier, certification, or network error': 'GR arrêté suite à une erreur applier, certification ou réseau',
    'Member lost network contact with the majority of Group Replication peers': 'Membre ayant perdu le contact réseau avec la majorité du groupe',
    'Group Replication is OFFLINE on this node — it does not participate in quorum or receive writes': 'GR HORS LIGNE sur ce nœud — exclu du quorum et des écritures',
    'Read-Write enabled (read_only=OFF, super_read_only=OFF): accepts write transactions': 'Lecture-Écriture activée (read_only=OFF, super_read_only=OFF)',
    'Super Read-Only (super_read_only=ON): blocks ALL writes including SUPER/admin accounts': 'Super Lecture Seule (super_read_only=ON) : bloque TOUTES les écritures',
    'Read-Only (read_only=ON): blocks non-SUPER writes while allowing replication appliers': 'Lecture Seule (read_only=ON) : bloque les écritures hors SUPER',
    'Node is unreachable and excluded from all HAProxy frontend pools': 'Nœud injoignable et exclu des pools frontends HAProxy',
    'HAProxy routes both Read-Write and Read-Only frontend traffic to this node (Multi-Primary)': 'HAProxy route le trafic RW et RO vers ce nœud (Multi-Primary)',
    'HAProxy routes Read-Write frontend traffic to this node (UP in mysql_primary)': 'HAProxy route le trafic RW vers ce nœud (UP dans mysql_primary)',
    'HAProxy routes Read-Only frontend traffic to this node (UP in mysql_secondaries)': 'HAProxy route le trafic RO vers ce nœud (UP dans mysql_secondaries)',
    'HAProxy routes frontend traffic to this node': 'HAProxy route le trafic frontend vers ce nœud',
    'MySQL is UP on its direct port, but HAProxy marks this node DOWN in RW/RO pools — clients cannot reach it via HAProxy frontends': 'MySQL actif sur son port direct, mais HAProxy le marque DOWN — inaccessible via les frontends',
    '3-layer status mismatch: mysqld is directly reachable on its host port, while Group Replication membership or HAProxy L7 frontend routing excludes it': 'Écart 3 couches : mysqld répond en direct, mais GR ou le routage L7 HAProxy l’exclut',
    'Direct host TCP port mapped to this container MySQL port 3306 (bypasses HAProxy)': 'Port TCP hôte mappé vers 3306 du conteneur (contourne HAProxy)',
    'Open a dedicated SQL Workbench tab directly targeting this node': 'Ouvrir un onglet SQL ciblant directement ce nœud',
    'MySQL server version reported by @@version / Group Replication metadata': 'Version MySQL remontée par @@version / métadonnées GR',
    'Current open client threads (Threads_connected) and server uptime since start': 'Connexions ouvertes (Threads_connected) et durée de fonctionnement',
    'User database schema currently present on this node': 'Schéma utilisateur présent sur ce nœud',
    'Dataset schema is present on the cluster': 'Le schéma est présent sur le cluster',
    'Dataset SQL files found locally and ready to inject': 'Fichiers SQL présents localement et prêts à injecter',
    'Dataset SQL files missing in local test_db directory': 'Fichiers SQL absents du dossier local test_db',
    'Target MySQL schema name created by this dataset': 'Schéma MySQL cible créé par ce jeu',
    'Load dataset onto PRIMARY node and verify automatic Group Replication': 'Charger le jeu sur le PRIMARY et vérifier la réplication',
    'Current execution status of this asynchronous dataset injection job': 'Statut actuel de ce job asynchrone d’injection'
  };
  const trTip = (s) => {
    if (!s) return s;
    if (FR_TIP[s]) return FR_TIP[s];
    if (s.startsWith('Global Transaction Identifier (@@gtid_executed): ')) return 'Identifiant global de transaction (@@gtid_executed) : ' + s.slice(47);
    if (s.startsWith('Active TLS cipher negotiated on monitoring connection: ')) return 'Chiffrement TLS négocié sur la connexion de sonde : ' + s.slice(55);
    if (s.startsWith('Schema replicated and verified on ')) return 'Schéma répliqué et vérifié sur ' + s.slice(34);
    if (s.startsWith('Schema not yet present on ')) return 'Schéma absent sur ' + s.slice(26);
    return s;
  };

  // Viewport-clamped floating tooltip portal (#mdb-tooltip) immune to overflow clipping.
  let tipEl = null, tipTarget = null;
  function hideTip() {
    tipTarget = null;
    if (tipEl) tipEl.hidden = true;
  }
  function showTip(el) {
    if (!st.help || document.body.classList.contains('hide-help')) return hideTip();
    const text = (st.lang === 'fr' && (el.dataset.tipFr || trTip(el.dataset.tip))) || el.dataset.tip;
    if (!text) return hideTip();
    if (!tipEl) {
      tipEl = document.createElement('div');
      tipEl.id = 'mdb-tooltip';
      tipEl.className = 'mdb-tip';
      tipEl.setAttribute('role', 'tooltip');
      document.body.appendChild(tipEl);
    }
    tipTarget = el;
    tipEl.textContent = text;
    tipEl.hidden = false;
    const r = el.getBoundingClientRect();
    const tw = tipEl.offsetWidth || 0, th = tipEl.offsetHeight || 0;
    const vw = window.innerWidth || 1024, vh = window.innerHeight || 768;
    const pad = 8, gap = 8;
    let top = r.top - th - gap;
    if (top < pad) top = r.bottom + gap;
    top = Math.max(pad, Math.min(vh - th - pad, top));
    let left = r.left + (r.width - tw) / 2;
    left = Math.max(pad, Math.min(vw - tw - pad, left));
    tipEl.style.top = `${Math.round(top)}px`;
    tipEl.style.left = `${Math.round(left)}px`;
  }
  const closestTip = (n) => (n && typeof n.closest === 'function' ? n.closest('[data-tip]:not([data-tip=""])') : null);
  document.addEventListener('mouseover', (e) => {
    const el = closestTip(e.target);
    if (!el) hideTip();
    else if (el !== tipTarget) showTip(el);
  });
  document.addEventListener('mouseout', (e) => { if (tipTarget && !closestTip(e.relatedTarget)) hideTip(); });
  document.addEventListener('pointerdown', hideTip, true);
  document.addEventListener('focusin', (e) => { const el = closestTip(e.target); if (el) showTip(el); else hideTip(); });
  document.addEventListener('focusout', hideTip);
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') hideTip(); });
  window.addEventListener('scroll', hideTip, true);
  window.addEventListener('resize', hideTip);
  window.addEventListener('blur', hideTip);

  // Shared HAProxy & Group Replication explanatory tooltip helpers.
  function feTip(name) {
    const s = String(name || '');
    if (st.lang === 'fr') {
      if (/rw|primary/i.test(s)) return 'Frontend RW : route les écritures uniquement vers les nœuds PRIMARY GR ONLINE';
      if (/ro|secondar/i.test(s)) return 'Frontend RO : répartit les lectures sur les nœuds GR ONLINE éligibles';
      if (/stats/i.test(s)) return 'Écouteur HTTP des statistiques et administration HAProxy';
      return 'Écouteur frontend HAProxy exposé aux clients';
    }
    if (/rw|primary/i.test(s)) return 'Read-Write frontend: routes client write connections only to GR ONLINE writable PRIMARY node(s)';
    if (/ro|secondar/i.test(s)) return 'Read-Only frontend: load-balances read traffic across GR ONLINE eligible nodes';
    if (/stats/i.test(s)) return 'HAProxy HTTP statistics and administration listener';
    return 'HAProxy client-facing frontend listener';
  }
  function proxyPoolTip(px) {
    const s = String(px || '');
    if (st.lang === 'fr') {
      if (/primary|_rw$/i.test(s)) return 'Pool RW (mysql_primary) : écritures sur les PRIMARY GR ONLINE';
      if (/secondar|_ro$/i.test(s)) return 'Pool RO (mysql_secondaries) : lectures sur les secondaires GR ONLINE (ou primaires Multi-Primary)';
      if (/stats/i.test(s)) return 'Backend interne du tableau de bord HTTP HAProxy';
      return 'Pool de serveurs backend HAProxy';
    }
    if (/primary|_rw$/i.test(s)) return 'Read-Write backend pool (mysql_primary): accepts writes only on GR ONLINE writable PRIMARY members';
    if (/secondar|_ro$/i.test(s)) return 'Read-Only backend pool (mysql_secondaries): serves reads on GR ONLINE secondaries (or all ONLINE primaries in Multi-Primary)';
    if (/stats/i.test(s)) return 'Internal HAProxy HTTP stats dashboard backend';
    return 'HAProxy backend server pool';
  }
  function hapStateTip(status) {
    const s = String(status || '').toUpperCase();
    if (st.lang === 'fr') {
      if (s === 'OPEN') return 'OUVERT : écouteur frontend actif acceptant les connexions clients';
      if (s.startsWith('UP')) return 'UP : serveur backend sain recevant le trafic frontend';
      if (s.startsWith('DOWN')) return 'DOWN : serveur backend en échec de sonde, exclu du trafic';
      if (s.startsWith('MAINT')) return 'MAINT : serveur désactivé manuellement pour maintenance';
      return 'État opérationnel HAProxy actuel pour cet écouteur ou backend';
    }
    if (s === 'OPEN') return 'OPEN: frontend listener is bound and accepting incoming client connections';
    if (s.startsWith('UP')) return 'UP: backend server passed health checks and actively receives routed frontend traffic';
    if (s.startsWith('DOWN')) return 'DOWN: backend server failed health checks and is excluded from frontend traffic';
    if (s.startsWith('MAINT')) return 'MAINT: server manually disabled for maintenance';
    return 'Current HAProxy operational state for this listener or backend';
  }
  function hapCheckTip(code, ms) {
    const c = String(code || '').toUpperCase();
    if (st.lang === 'fr') {
      const fSuf = ms != null ? ` (${ms} ms)` : '';
      if (c === 'L7OK') return `L7OK : sonde HTTP L7 GR a retourné 200 — nœud GR ONLINE éligible${fSuf}`;
      if (c === 'L7STS') return `L7STS : sonde HTTP L7 GR a retourné 503 — nœud exclu (GR OFFLINE, lecture seule ou rôle incompatible)${fSuf}`;
      if (c === 'L4OK') return `L4OK : poignée de main TCP L4 réussie (socket ouvert, sans vérifier GR)${fSuf}`;
      if (c === 'L4CON') return `L4CON : connexion TCP refusée par le sidecar ou MySQL${fSuf}`;
      if (c === 'L4TOUT' || c === 'L7TOUT') return `${c} : délai d'attente de la sonde dépassé${fSuf}`;
      if (c === 'INI') return `INI : initialisation des premières sondes de santé${fSuf}`;
      return `Dernier code de sonde de santé HAProxy${fSuf}`;
    }
    const suf = ms != null ? ` (${ms}ms probe latency)` : '';
    if (c === 'L7OK') return `L7OK: Layer-7 HTTP GR health check returned HTTP 200 — node is GR ONLINE and eligible for this pool${suf}`;
    if (c === 'L7STS') return `L7STS: Layer-7 HTTP GR health check returned HTTP 503 — node excluded (GR OFFLINE, read-only, or wrong role)${suf}`;
    if (c === 'L4OK') return `L4OK: Layer-4 TCP port handshake succeeded (verifies TCP socket open, not GR state)${suf}`;
    if (c === 'L4CON') return `L4CON: TCP connection refused by the health check sidecar or MySQL port${suf}`;
    if (c === 'L4TOUT' || c === 'L7TOUT') return `${c}: health check probe timed out before receiving a response${suf}`;
    if (c === 'INI') return `INI: initializing — waiting for initial health check probes to finish${suf}`;
    return `Last HAProxy health check result code${suf}`;
  }
  function nodeProxyState(n) {
    const bks = (st.status && st.status.proxy && Array.isArray(st.status.proxy.backends)) ? st.status.proxy.backends : [];
    let rw = n.proxy_rw_status, ro = n.proxy_ro_status;
    if (rw === undefined && ro === undefined) {
      rw = ''; ro = '';
      for (const b of bks) {
        if (b.server !== n.id && b.server !== n.container) continue;
        if (/primary|_rw$/i.test(b.proxy || '')) rw = b.status || '';
        else if (/secondar|_ro$/i.test(b.proxy || '')) ro = b.status || '';
      }
    }
    const rwUp = String(rw || '').toUpperCase().startsWith('UP');
    const roUp = String(ro || '').toUpperCase().startsWith('UP');
    const routable = typeof n.proxy_routable === 'boolean' ? n.proxy_routable : (rwUp || roUp);
    return { rw: rw || '', ro: ro || '', rwUp, roUp, routable };
  }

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
    if (o.body && typeof o.body === 'object' && !(typeof FormData !== 'undefined' && o.body instanceof FormData)) {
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
    hideTip();
    st.view = name;
    document.querySelectorAll('.view-section').forEach((s) => { s.hidden = s.id !== `view-${name}`; });
    document.querySelectorAll('.nav-btn').forEach((b) => {
      const on = b.dataset.view === name;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', String(on));
    });
    window.dispatchEvent(new CustomEvent('mdb:view', { detail: { view: name } }));
  }

  function populateEnvSelect(sols) {
    const sel = $('env-select');
    if (!sel) return;
    const list = (Array.isArray(sols) ? sols : []).map((s, i) => ({ ...s, _i: i })).sort((a, b) => (b.running ? 1 : 0) - (a.running ? 1 : 0) || a._i - b._i);
    if (st.env && !list.some((x) => x.id === st.env)) list.unshift({ id: st.env });
    sel.replaceChildren(...list.map((s) => new Option(`${s.running ? '● ' : ''}${s.id}${s.engine ? ` · ${s.engine} ${s.version || ''}` : ''}`, s.id)));
    if (st.env) sel.value = st.env;
  }

  async function loadSolutions() {
    const res = await api('/api/catalog/solutions').catch((e) => (console.warn(e), {}));
    st.sols = Array.isArray(res.solutions) ? res.solutions : [];
    populateEnvSelect(st.sols);
  }

  async function selectEnv(envId, view) {
    if (view) showView(view);
    if (!envId) return st.status;
    if (envId !== st.env) {
      st.status = null; st.ds = null; st.dsSeq++; st.tab = ''; st.dbSig = ''; st.job = null; st.jobId = null;
      clearInterval(st.jpoll); st.jpoll = null;
      if ($('d-list')) $('d-list').replaceChildren();
      if ($('w-pre')) renderPresets();
    }
    st.env = envId; window.mdbActiveEnv = envId;
    const sel = $('env-select');
    if (sel) { if (![...sel.options].some((o) => o.value === envId)) populateEnvSelect(st.sols); sel.value = envId; }
    await Promise.all([refreshStatus(true), refreshDs()]);
    if (envId !== st.env) return st.status;
    window.dispatchEvent(new CustomEvent('mdb:env-change', { detail: { env: st.env, status: st.status } }));
    return st.status;
  }

  function openSolution(envId, view = 'overview') {
    if (envId) window.dispatchEvent(new CustomEvent('mdb:solution', { detail: { env: envId } }));
    return selectEnv(envId, view);
  }

  function applyHelp() {
    document.body.classList.toggle('hide-help', !st.help);
    if (!st.help) hideTip();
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
    if (!s) return;
    $('env-pill').textContent = s.env || st.env || 'innodb';
    const ver = s.engine_version || (s.nodes && s.nodes[0] && s.nodes[0].member_version) || '';
    const engLbl = s.engine ? (s.engine === 'mysql' ? 'MySQL' : s.engine.toUpperCase()) : 'MySQL';
    if (ver) $('ver-pill').textContent = `${engLbl} ${ver}`;
    if (!p || !p.container) {
      $('p-name').textContent = 'direct'; $('p-state').className = 'badge cyan'; $('p-state').textContent = 'DIRECT';
      $('p-stats').hidden = true; banner('p-err', '');
      $('p-fe').replaceChildren(el('div', 'empty', t('noProxy')));
      const td = el('td', 'mut', t('noProxy')); td.colSpan = 6;
      $('p-bk').replaceChildren(el('tr', '', null, [td]));
      if (tipTarget && !tipTarget.isConnected) hideTip();
      return;
    }
    $('p-name').textContent = p.container || 'haproxy';
    const up = p.state === 'running';
    $('p-state').className = `badge ${up ? 'grn' : 'red'}`;
    $('p-state').textContent = L(p.state || 'stopped', up ? 'EN COURS' : 'ARRÊTÉ');
    const a = $('p-stats');
    a.hidden = !p.stats_url;
    a.href = safeUrl(p.stats_url);
    a.innerHTML = `<span class="dot ${p.stats_reachable ? 'grn' : 'red'}"></span>Stats${p.stats_port ? ` :${esc(p.stats_port)}` : ''}`;
    banner('p-err', p.error);

    const fe = (n) => ({ name: n, status: up ? 'OPEN' : 'DOWN', scur: 0, smax: 0, stot: 0, bin: 0, bout: 0 });
    const fes = (p.frontends && p.frontends.length) ? p.frontends : [
      ...(p.rw_port || s.supports_gr_admin ? [fe(`RW :${p.rw_port || 6446}`)] : []),
      ...(p.ro_port || s.supports_gr_admin ? [fe(`RO :${p.ro_port || 6447}`)] : [])
    ];
    $('p-fe').innerHTML = fes.map((f) => `
      <div class="fe"${tipAttr(feTip(f.name))}>
        <div class="chd"><span class="mono">${esc(f.name)}</span>${bdg(f.status === 'OPEN' ? 'grn' : 'amb', f.status === 'OPEN' ? L('OPEN', 'OUVERT') : f.status === 'DOWN' ? L('DOWN', 'ARRÊTÉ') : (f.status || '--'), hapStateTip(f.status))}</div>
        <div class="chd num mut mono"><span${tipAttr('Active current sessions / peak concurrent sessions (total cumulative connections)')}>${esc(f.scur)}/${esc(f.smax)} (${esc(f.stot)})</span><span${tipAttr('Bytes received from clients (↓) and sent back to clients (↑)')}>↓${fmtB(f.bin)} ↑${fmtB(f.bout)}</span></div>
      </div>`).join('');

    const bks = Array.isArray(p.backends) ? p.backends : [];
    $('p-bk').innerHTML = bks.length ? bks.map((b) => `
      <tr>
        <td${tipAttr(proxyPoolTip(b.proxy))}>${esc(b.proxy)}</td>
        <td${tipAttr('Target MySQL backend container inside this HAProxy pool')}>${esc(b.server)}</td>
        <td>${bdg(String(b.status || '').startsWith('UP') ? 'grn' : 'red', b.status, hapStateTip(b.status))}</td>
        <td${tipAttr(hapCheckTip(b.check_status, b.check_duration_ms ?? 0))}>${esc(b.check_status || '—')} <span class="mut">${esc(b.check_duration_ms ?? 0)}ms</span></td>
        <td${tipAttr('Active current sessions / total cumulative sessions handled by this backend')}>${esc(b.scur)}/${esc(b.stot)}</td>
        <td${tipAttr('Bytes received from (↓) and sent to (↑) this backend server')}>↓${fmtB(b.bin)} ↑${fmtB(b.bout)}</td>
      </tr>`).join('') : `<tr><td colspan="6" class="mut">${esc(t('noBk'))}</td></tr>`;
    if (tipTarget && !tipTarget.isConnected) hideTip();
  }

  function renderNodes() {
    const nodes = (st.status && Array.isArray(st.status.nodes)) ? st.status.nodes : [];
    const isGR = Boolean(st.status && st.status.supports_gr_admin);
    const on = nodes.filter((n) => isGR ? (n.member_state === 'ONLINE' && n.reachable) : (n.member_state === 'ONLINE' || (!n.member_state && n.reachable))).length;
    const cp = $('cl-pill');
    cp.className = `badge ${nodes.length && on === nodes.length ? 'grn' : on > 0 ? 'amb' : 'red'}`;
    cp.textContent = nodes.length ? `${on}/${nodes.length} ${L('ONLINE', 'EN LIGNE')}` : '--';

    const grid = $('nodes');
    if (!nodes.length) {
      grid.classList.remove('uniform');
      grid.innerHTML = `
        <article class="card node hero-span">
          <div class="empty">${esc(t('noNodes'))}</div>
          <div><button type="button" class="btn sm pri" data-open-cat="1">${esc(t('openSol'))}</button></div>
        </article>`;
      if (tipTarget && !tipTarget.isConnected) hideTip();
      return;
    }
    const isPri = (n) => /^(PRIMARY|MASTER|LEADER|COORDINATOR)$/i.test(n.member_role || '');
    if (!isGR) {
      const s2 = [...nodes].sort((a, b) => isPri(b) - isPri(a)), hero = s2.filter(isPri).length === 1 && s2.length >= 3;
      grid.classList.toggle('uniform', !hero);
      const eng = ((st.status && st.status.engine) || 'DB').toUpperCase();
      grid.replaceChildren(...s2.map((n) => {
        const pri = isPri(n), role = n.member_role || 'NODE', id = n.id || n.container, dbs = Array.isArray(n.databases) ? n.databases : [];
        const jb = el('button', 'btn sm', 'SQL ↗'); jb.type = 'button'; jb.dataset.jump = id;
        const bgs = [
          el('span', `badge ${n.reachable ? 'grn' : 'red'}`, `${eng} ${n.reachable ? 'UP' : L('DOWN', 'ARRÊTÉ')}`),
          el('span', `badge ${pri ? 'grn' : /REPLICA|SECONDARY/i.test(role) ? 'cyan' : 'mut'}`, role)
        ];
        if (n.reachable) bgs.push(el('span', `badge ${n.read_only ? 'amb' : 'grn'}`, n.read_only ? 'RO' : 'RW'));
        if (nodeProxyState(n).routable) bgs.push(el('span', 'badge grn', 'PROXY UP'));
        const kvs = [['Version', n.member_version || '—', 'num'], ['State', n.docker_state || '—', ''], ['Role', role, ''], ['Port', `:${n.host_port || '—'}`, 'num']]
          .map(([k, v, c]) => el('div', 'kv', null, [el('b', '', k), el('span', c, v)]));
        const kids = [
          el('div', 'chd', null, [el('div', 'row', null, [el('span', `dot ${n.reachable ? 'grn' : 'red'}`), el('h3', '', id), el('span', 'port', `:${n.host_port || '-'}`)]), jb]),
          el('div', 'node-badges', null, bgs), el('div', 'kv-g', null, kvs)
        ];
        if (dbs.length) kids.push(el('div', 'row sm-gap', null, dbs.map((d) => el('span', 'pill', d))));
        if (n.error) kids.push(el('div', 'banner err', n.error));
        return el('article', ['card', 'node', pri && hero ? 'hero-span' : '', !n.reachable ? 'down' : pri ? 'pri' : ''].filter(Boolean).join(' '), null, kids);
      }));
      if (tipTarget && !tipTarget.isConnected) hideTip();
      return;
    }
    const sorted = [...nodes].sort((a, b) => (b.member_role === 'PRIMARY') - (a.member_role === 'PRIMARY'));
    const priCount = sorted.filter((n) => n.member_role === 'PRIMARY').length;
    const singleHero = priCount === 1 && sorted.length >= 3;
    grid.classList.toggle('uniform', !singleHero);

    grid.innerHTML = sorted.map((n) => {
      const pri = n.member_role === 'PRIMARY';
      const role = n.member_role || 'NODE';
      const grState = n.member_state || 'OFFLINE';
      const grCls = grState === 'ONLINE' ? 'grn' : grState === 'RECOVERING' ? 'amb' : 'red';
      const ro = n.read_only ? (n.super_read_only ? 'SRO' : 'RO') : 'RW';
      const px = nodeProxyState(n);
      const degraded = Boolean(n.reachable && (grState !== 'ONLINE' || !px.routable));

      const procTip = n.reachable
        ? 'MySQL daemon (mysqld) is running and directly reachable on its host port'
        : 'MySQL daemon is unreachable or its Docker container is stopped';
      const roleTip = pri
        ? 'Group Replication PRIMARY: accepts read-write transactions and replicates them to peers'
        : role === 'SECONDARY'
          ? 'Group Replication SECONDARY: applies replicated transactions and serves read-only queries'
          : 'Not currently assigned a Group Replication role (standalone or detached from the group)';
      const grTip = grState === 'ONLINE'
        ? 'Group Replication member is ONLINE, synchronized, and participating in cluster quorum'
        : grState === 'RECOVERING'
          ? 'Member is rejoining Group Replication and catching up missing transactions from a donor'
          : grState === 'ERROR'
            ? 'Group Replication stopped due to an applier, certification, or network error'
            : grState === 'UNREACHABLE'
              ? 'Member lost network contact with the majority of Group Replication peers'
              : 'Group Replication is OFFLINE on this node — it does not participate in quorum or receive writes';
      const roTip = ro === 'RW'
        ? 'Read-Write enabled (read_only=OFF, super_read_only=OFF): accepts write transactions'
        : ro === 'SRO'
          ? 'Super Read-Only (super_read_only=ON): blocks ALL writes including SUPER/admin accounts'
          : 'Read-Only (read_only=ON): blocks non-SUPER writes while allowing replication appliers';

      let feLbl = L('PROXY DOWN', 'PROXY ARRÊTÉ'), feCls = 'red', feBdgTip = 'Node is unreachable and excluded from all HAProxy frontend pools';
      if (px.routable) {
        if (px.rwUp && px.roUp) {
          feLbl = 'FRONTEND RW+RO'; feCls = 'grn';
          feBdgTip = 'HAProxy routes both Read-Write and Read-Only frontend traffic to this node (Multi-Primary)';
        } else if (px.rwUp) {
          feLbl = 'FRONTEND RW'; feCls = 'grn';
          feBdgTip = 'HAProxy routes Read-Write frontend traffic to this node (UP in mysql_primary)';
        } else if (px.roUp) {
          feLbl = 'FRONTEND RO'; feCls = 'cyan';
          feBdgTip = 'HAProxy routes Read-Only frontend traffic to this node (UP in mysql_secondaries)';
        } else {
          feLbl = L('FRONTEND UP', 'FRONTEND ACTIF'); feCls = 'grn';
          feBdgTip = 'HAProxy routes frontend traffic to this node';
        }
      } else if (n.reachable) {
        feLbl = L('FRONTEND NOT ROUTABLE', 'FRONTEND HORS ROUTE'); feCls = 'amb';
        feBdgTip = 'MySQL is UP on its direct port, but HAProxy marks this node DOWN in RW/RO pools — clients cannot reach it via HAProxy frontends';
      }

      let diagHtml = '';
      if (degraded) {
        const key = grState !== 'ONLINE' ? (px.routable ? 'diagStale' : 'diagGrOff') : 'diagExcl';
        const msg = t(key).replace('{p}', String(n.host_port || '?')).replace('{s}', grState);
        const diagTip = '3-layer status mismatch: mysqld is directly reachable on its host port, while Group Replication membership or HAProxy L7 frontend routing excludes it';
        diagHtml = `<div class="node-diag ${grState !== 'ONLINE' ? 'crit' : ''}"${tipAttr(diagTip)}><span class="dot ${grState !== 'ONLINE' ? 'red' : 'amb'}"></span><span>${esc(msg)}</span></div>`;
      }

      const cardCls = ['card', 'node'];
      if (pri && singleHero) cardCls.push('hero-span');
      if (!n.reachable) cardCls.push('down');
      else if (degraded) cardCls.push('degraded');
      else if (pri) cardCls.push('pri');

      const dbs = Array.isArray(n.databases) ? n.databases : [];
      const gtidTip = `Global Transaction Identifier (@@gtid_executed): ${n.gtid_executed || 'none'}`;
      return `
        <article class="${cardCls.join(' ')}">
          <div class="chd">
            <div class="row">
              <span class="dot ${!n.reachable ? 'red' : degraded ? 'amb' : grCls}"${tipAttr(procTip)}></span>
              <h3>${esc(n.id || n.container)}</h3>
              <span class="port"${tipAttr('Direct host TCP port mapped to this container MySQL port 3306 (bypasses HAProxy)')}>:${esc(n.host_port)}</span>
            </div>
            <button type="button" class="btn sm" data-jump="${esc(n.id)}" data-tip="Open a dedicated SQL Workbench tab directly targeting this node">SQL ↗</button>
          </div>
          <div class="node-badges">
            ${bdg(n.reachable ? 'grn' : 'red', n.reachable ? 'MYSQL UP' : L('MYSQL DOWN', 'MYSQL ARRÊTÉ'), procTip)}
            ${bdg(pri ? 'grn' : role === 'SECONDARY' ? 'cyan' : 'mut', role, roleTip)}
            ${bdg(grCls, `GR ${grState === 'ONLINE' ? L('ONLINE', 'EN LIGNE') : grState}`, grTip)}
            ${n.reachable ? bdg(n.read_only ? 'amb' : 'grn', ro, roTip) : ''}
            ${bdg(feCls, feLbl, feBdgTip)}
          </div>
          ${diagHtml}
          <div class="kv-g">
            <div class="kv"${tipAttr('MySQL server version reported by @@version / Group Replication metadata')}><b>Version</b><span class="num">${esc(n.member_version || '—')}</span></div>
            <div class="kv"${tipAttr(`Active TLS cipher negotiated on monitoring connection: ${n.ssl_cipher || 'none'}`)}><b>TLS</b><span>${esc(n.ssl_cipher || '—')}</span></div>
            <div class="kv"${tipAttr('Current open client threads (Threads_connected) and server uptime since start')}><b>Conn / Up</b><span class="num">${esc(n.threads_connected ?? 0)} · ${fmtUp(n.uptime_sec)}</span></div>
            <div class="kv"${tipAttr(gtidTip)}><b>GTID</b><span class="num">${esc(sGtid(n.gtid_executed))}</span></div>
          </div>
          ${dbs.length ? `<div class="row sm-gap">${dbs.map((d) => `<span class="pill"${tipAttr('User database schema currently present on this node')}>${esc(d)}</span>`).join('')}</div>` : ''}
          ${n.error ? `<div class="banner err">${esc(n.error)}</div>` : ''}
        </article>`;
    }).join('');
    if (tipTarget && !tipTarget.isConnected) hideTip();
  }

  async function refreshStatus(force) {
    if (st.busy && !force) return;
    st.busy = true;
    const seq = ++st.seq;
    try {
      const res = await api(st.env ? `/api/status?env=${encodeURIComponent(st.env)}` : '/api/status');
      if (seq !== st.seq) return;
      st.status = res;
      if (!st.env && res.env) { st.env = res.env; window.mdbActiveEnv = st.env; if ($('env-select')) $('env-select').value = st.env; }
      banner('g-err', '');
      $('sync-ts').textContent = new Date().toTimeString().slice(0, 8);
      renderProxy();
      renderNodes();
      onStatusSync();
      window.dispatchEvent(new CustomEvent('mdb:status', { detail: { status: st.status } }));
    } catch (e) { if (seq === st.seq) banner('g-err', e.message); }
    finally { if (seq === st.seq) st.busy = false; }
  }

  const setPoll = () => { clearInterval(st.poll); st.poll = st.auto ? setInterval(refreshStatus, 5000) : null; };

  // Feature hooks populated by the Workbench & Dataset Injector section.
  let onLangSync = () => {};
  let onStatusSync = () => {};
  let onManualRefresh = () => {};
  let openSqlTab = () => showView('workbench');

  // Expose shared runtime hook for additive admin.js, catalog.js, and ops.js modules.
  window.mdbActiveEnv = st.env;
  window.mdbSelectEnv = selectEnv;
  window.MDB = {
    api, t, esc, toast, showView, openSolution, selectEnv, refreshStatus, hideTip, hapStateTip, hapCheckTip,
    openSqlTab: (id) => openSqlTab(id),
    get env() { return st.env; },
    get lang() { return st.lang; },
    get status() { return st.status; },
    get helpVisible() { return st.help; }
  };
  if ($('env-select')) $('env-select').addEventListener('change', (e) => selectEnv(e.target.value));
  window.addEventListener('mdb:select-env', (e) => { const d = e.detail || {}; if (d.env) selectEnv(d.env, d.view); });
  loadSolutions();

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

  // Multi-tab per-node SQL workbench and test_db dataset injector.
  Object.assign(DYN, {
    running: ['Running...', 'Exécution...'],
    noHist: ['No queries on this tab yet.', 'Aucune requête sur cet onglet.'],
    defDb: ['(default schema)', '(base par défaut)'],
    rows: ['rows', 'lignes'], trunc: ['truncated', 'tronqué'],
    empty: ['OK — 0 rows returned.', 'OK — 0 ligne retournée.'],
    hint: ['Pick a preset or enter SQL and press Ctrl+Enter.', 'Choisissez un preset ou tapez du SQL puis Ctrl+Entrée.'],
    inst: ['Installed', 'Installée'], avail: ['Available', 'Disponible'], unavail: ['Unavailable', 'Indisponible'],
    inj: ['Inject', 'Injecter'], reinj: ['Re-inject', 'Réinjecter'], injRun: ['Injecting...', 'Injection...'],
    noJob: ['Click Inject to load a dataset and verify replication across all nodes.', 'Cliquez sur Injecter pour charger une base et vérifier sa réplication.'],
    job: ['Job', 'Job'], verif: ['Replicated', 'Répliquée'],
    noDs: ['No datasets discovered.', 'Aucun jeu détecté.'],
    noTargets: ['No SQL targets available.', 'Aucune cible SQL disponible.'],
    pMem: ['GR Members', 'Membres GR'], pDb: ['Databases', 'Bases'],
    pInf: ['Server / Role', 'Serveur / Rôle'], pRd: ['Test Read', 'Test Lecture'], pWr: ['Write / RO Guard', 'Test Écriture / RO'],
    pVer: ['Version', 'Version'], pRepl: ['Replication', 'Réplication']
  });

  const MYSQL_PRESETS = [
    ['pMem', 'SELECT MEMBER_HOST, MEMBER_ROLE, MEMBER_STATE, MEMBER_VERSION FROM performance_schema.replication_group_members ORDER BY MEMBER_HOST;', 'Query Group Replication member roles, states, and versions'],
    ['pDb', 'SHOW DATABASES;', 'List all schemas currently visible on this target'],
    ['pInf', 'SELECT @@hostname AS host, @@read_only AS ro, @@super_read_only AS sro, @@version AS ver, @@gtid_executed AS gtid;', 'Inspect target hostname, read-only flags, version, and executed GTID set'],
    ['pRd', 'SELECT @@hostname AS served_by, @@read_only AS read_only, NOW() AS ts, CONNECTION_ID() AS conn_id;', 'Test read routing and see which backend server answered the query'],
    ['pWr', 'CREATE DATABASE IF NOT EXISTS _mdb_probe;\nCREATE TABLE IF NOT EXISTS _mdb_probe.heartbeat (id INT AUTO_INCREMENT PRIMARY KEY, writer VARCHAR(64), ts TIMESTAMP DEFAULT CURRENT_TIMESTAMP);\nINSERT INTO _mdb_probe.heartbeat (writer) VALUES (@@hostname);\nSELECT * FROM _mdb_probe.heartbeat ORDER BY id DESC LIMIT 5;', 'Test write capability on PRIMARY or verify READ_ONLY guard rejection on secondaries']
  ];
  function presetsFor(eng) {
    const e = String(eng || '').toLowerCase();
    if (e === 'mongodb') {
      return [
        ['pInf', 'db.hello()', 'Inspect replica set role and topology'],
        ['pRepl', 'rs.status()', 'Inspect replica set status'],
        ['pDb', 'db.adminCommand({listDatabases:1,nameOnly:true})', 'List databases']
      ];
    }
    if (e === 'postgres' || e === 'cockroachdb' || e === 'yugabytedb') {
      const p = [
        ['pVer', 'SELECT version();', 'Inspect engine version'],
        ['pInf', e === 'cockroachdb' ? 'SELECT current_database();' : 'SELECT current_database(), inet_server_addr();', 'Inspect active database and server address'],
        ['pDb', e === 'cockroachdb' ? 'SHOW DATABASES;' : 'SELECT datname FROM pg_database ORDER BY 1;', 'List databases']
      ];
      if (e === 'postgres') p.push(['pRepl', 'SELECT * FROM pg_stat_replication;', 'Inspect streaming replication workers']);
      return p;
    }
    return (st.status && st.status.supports_gr_admin) ? MYSQL_PRESETS : MYSQL_PRESETS.slice(1);
  }

  const targets = () => {
    const s = st.status;
    if (!s) return [];
    if (Array.isArray(s.targets) && s.targets.length) return s.targets;
    return (s.nodes || []).filter((n) => n.docker_state === 'running' || n.reachable).map((n) => ({ id: n.id || n.container, kind: 'node', port: n.host_port || '' }));
  };
  const tabOf = (id) => {
    const pre = presetsFor(st.status && st.status.engine);
    const defSql = (pre.find((x) => x[0] === 'pRd') || pre.find((x) => x[0] === 'pInf') || pre[0] || MYSQL_PRESETS[3])[1];
    return (st.tabs[`${st.env || 'default'}:${id}`] ||= { sql: defSql, db: '', run: false, res: null, hist: [] });
  };

  openSqlTab = (targetId) => {
    if (targetId) st.tab = targetId;
    showView('workbench');
    renderTabs();
    renderDbs();
    renderWb();
  };

  function renderTabs() {
    const list = targets(), prev = st.tab;
    if (list.length && !list.some((x) => x.id === st.tab)) st.tab = list[0].id;
    else if (!list.length) st.tab = '';
    const byId = Object.fromEntries(((st.status && st.status.nodes) || []).map((n) => [n.id, n]));
    $('w-tabs').innerHTML = list.length ? list.map((tg) => {
      const tb = tabOf(tg.id), n = byId[tg.id], on = tg.id === st.tab;
      const dc = tb.run ? 'amb pulse' : (tb.res && !tb.res.ok ? 'red' : (n && n.member_role === 'PRIMARY' ? 'grn' : 'cyan'));
      const tgTip = tg.kind === 'proxy'
        ? `Route SQL through HAProxy endpoint ${tg.id} on port :${tg.port}`
        : `Run SQL directly on node ${tg.id} via host port :${tg.port} (bypasses HAProxy)`;
      return `<button type="button" role="tab" class="tab ${on ? 'active' : ''}" aria-selected="${on}" data-tab="${esc(tg.id)}"${tipAttr(tgTip)}>
        <span class="dot ${dc}"></span><span>${esc(tg.id)}</span><span class="mut">:${esc(tg.port)}</span>
      </button>`;
    }).join('') : `<span class="mut">${esc(t('noTargets'))}</span>`;
    return prev !== st.tab;
  }

  function renderDbs() {
    const dbs = new Set();
    ((st.status && st.status.nodes) || []).forEach((n) => (n.databases || []).forEach((d) => dbs.add(d)));
    const sorted = [...dbs].sort(), sig = `${st.lang}\0${sorted.join('\0')}`, sel = $('w-db');
    if (sig !== st.dbSig) {
      st.dbSig = sig;
      sel.innerHTML = [`<option value="">${esc(t('defDb'))}</option>`, ...sorted.map((d) => `<option value="${esc(d)}">${esc(d)}</option>`)].join('');
    }
    sel.value = st.tab && dbs.has(tabOf(st.tab).db) ? tabOf(st.tab).db : '';
  }

  function renderWb() {
    if (!st.tab) {
      $('w-run').disabled = true;
      $('w-meta').innerHTML = '';
      $('w-hist').innerHTML = '';
      $('w-res').innerHTML = `<div class="empty">${esc(t('noTargets'))}</div>`;
      return;
    }
    const tb = tabOf(st.tab), ed = $('w-sql'), r = tb.res;
    if (ed.value !== tb.sql) ed.value = tb.sql;
    $('w-run').disabled = tb.run;
    $('w-run').querySelector('span').textContent = tb.run ? t('running') : (st.lang === 'fr' ? FR_STATIC.run : 'Run');
    $('w-meta').innerHTML = r ? [
      r.hostname ? bdg('cyan', `@@hostname: ${r.hostname}`, 'Backend MySQL server hostname that executed this query') : '',
      r.hostname ? bdg(r.read_only ? 'amb' : 'grn', r.read_only ? 'READ_ONLY' : 'READ_WRITE', r.read_only ? 'Target server is currently in read-only mode' : 'Target server accepts write statements') : '',
      bdg('mut', `${r.elapsed_ms ?? 0} ms`, 'Server-side SQL execution duration in milliseconds'),
      r.ok ? bdg('mut', `${r.row_count ?? 0} ${t('rows')}${r.truncated ? ` (${t('trunc')})` : ''}`, 'Number of rows returned by the query') : ''
    ].join('') : bdg('mut', st.tab, 'Active SQL Workbench target');
    banner('w-err', r && !r.ok ? (r.error || 'SQL error') : '');

    if (!r) {
      $('w-res').innerHTML = `<div class="empty">${esc(t('hint'))}</div>`;
    } else if (!r.ok) {
      $('w-res').innerHTML = '';
    } else if (!r.columns || !r.columns.length) {
      $('w-res').replaceChildren(r.raw_output ? el('pre', 'jlog', r.raw_output) : el('div', 'empty', t('empty')));
    } else {
      const head = r.columns.map((c) => `<th>${esc(c)}</th>`).join('');
      const body = (r.rows || []).map((row) =>
        `<tr>${row.map((v) => v == null ? '<td class="mut">NULL</td>' : `<td title="${esc(v)}">${esc(v)}</td>`).join('')}</tr>`
      ).join('');
      $('w-res').innerHTML = `<div class="tbox"><table class="tbl"><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table></div>`;
    }

    $('w-hist').innerHTML = tb.hist.length ? tb.hist.map((h, i) => `
      <button type="button" class="hist" data-h="${i}" data-tip="Click to reload this previous SQL query into the editor">
        <span class="dot ${h.ok ? 'grn' : 'red'}"></span>
        <span class="hist-q">${esc(h.sql.replace(/\s+/g, ' '))}</span>
        <span class="mut num">${esc(h.host || st.tab)} · ${esc(h.ms)}ms · ${esc(h.ts)}</span>
      </button>`).join('') : `<div class="mut">${esc(t('noHist'))}</div>`;
  }

  function renderDs() {
    const ds = st.ds;
    if (!ds) return;
    $('d-dir').textContent = ds.test_db_dir || 'test_db';
    if (ds.supported === false) {
      $('d-list').replaceChildren(el('div', 'empty', t('dsUnsup')));
      return;
    }
    const items = Array.isArray(ds.datasets) ? ds.datasets : [];
    const run = st.job && st.job.status === 'running';
    const nodeIds = ((st.status && st.status.nodes) || []).map((n) => n.id);
    $('d-list').innerHTML = items.length ? items.map((d) => {
      const pres = new Set(d.nodes_present || []), pills = nodeIds.length ? nodeIds : [...pres];
      const lbl = d.installed ? ['grn', t('inst'), 'Dataset schema is present on the cluster'] : d.available ? ['cyan', t('avail'), 'Dataset SQL files found locally and ready to inject'] : ['mut', t('unavail'), 'Dataset SQL files missing in local test_db directory'];
      const act = run && st.job.dataset === d.id ? t('injRun') : d.installed ? t('reinj') : t('inj');
      return `
        <div class="ds-card">
          <div class="chd">
            <div><b>${esc(d.name || d.id)}</b> <code class="pill"${tipAttr('Target MySQL schema name created by this dataset')}>${esc(d.schema || d.id)}</code></div>
            ${bdg(lbl[0], lbl[1], lbl[2])}
          </div>
          <p class="ds-desc">${esc((st.lang === 'fr' && DS_DESC_FR[d.id]) || d.description || '')}</p>
          <div class="chd">
            <div class="row sm-gap">${pills.map((id) => `<span class="rep ${pres.has(id) ? 'ok' : ''}"${tipAttr(pres.has(id) ? `Schema replicated and verified on ${id}` : `Schema not yet present on ${id}`)}>${esc(id.replace(/^mysql\d*_/, ''))}</span>`).join('')}</div>
            <button type="button" class="btn sm ${d.available && !run ? 'pri' : ''}" data-inj="${esc(d.id)}" data-tip="Load dataset onto PRIMARY node and verify automatic Group Replication" ${!d.available || run ? 'disabled' : ''}>${esc(act)}</button>
          </div>
        </div>`;
    }).join('') : `<div class="empty">${esc(t('noDs'))}</div>`;
  }

  function renderJob() {
    const j = st.job, el = $('d-job');
    if (!j) {
      el.innerHTML = `<div class="sub">${esc(t('job'))}</div><div class="empty">${esc(t('noJob'))}</div>`;
      return;
    }
    const cls = j.status === 'succeeded' ? 'grn' : j.status === 'failed' ? 'red' : 'amb';
    const ver = Array.isArray(j.nodes_verified) ? j.nodes_verified : [];
    el.innerHTML = `
      <div class="chd">
        <div><span class="sub">${esc(t('job'))} · ${esc(j.id)}</span><div class="mono">${esc(j.dataset)}</div></div>
        <span class="badge ${cls}" data-tip="Current execution status of this asynchronous dataset injection job"><span class="dot ${cls} ${j.status === 'running' ? 'pulse' : ''}"></span>${esc(j.status === 'running' ? L('running', 'EN COURS') : j.status === 'succeeded' ? L('succeeded', 'RÉUSSI') : j.status === 'failed' ? L('failed', 'ÉCHOUÉ') : j.status)}</span>
      </div>
      ${ver.length ? `<div class="row sm-gap"><span class="mut">${esc(t('verif'))}:</span>${ver.map((v) => `<span class="rep ok" data-tip="Dataset replication verified on this node">${esc(v)}</span>`).join('')}</div>` : ''}
      ${j.error ? `<div class="banner err">${esc(j.error)}</div>` : ''}
      <pre class="jlog" id="jlog">${esc((j.logs || []).join('\n') || '...')}</pre>`;
    const pre = $('jlog');
    if (pre) pre.scrollTop = pre.scrollHeight;
  }

  async function refreshDs() {
    const envAtStart = st.env, seq = ++st.dsSeq;
    try {
      const ds = await api(envAtStart ? `/api/datasets?env=${encodeURIComponent(envAtStart)}` : '/api/datasets');
      if (envAtStart !== st.env || seq !== st.dsSeq) return;
      st.ds = ds;
      banner('d-err', '');
      const jobs = Array.isArray(st.ds.jobs) ? st.ds.jobs : [];
      if (jobs.length) {
        const cur = jobs.find((j) => j.id === st.jobId) || jobs.find((j) => j.status === 'running') || jobs[0];
        st.job = cur;
        st.jobId = cur.id;
        if (cur.status === 'running') pollJob(cur.id);
      } else {
        st.job = null;
        st.jobId = null;
      }
      renderDs();
      renderJob();
    } catch (e) { if (envAtStart === st.env && seq === st.dsSeq) banner('d-err', e.message); }
  }

  async function runQuery() {
    if (!st.tab) return;
    const envAtStart = st.env, tabAtStart = st.tab, tb = tabOf(tabAtStart), sql = $('w-sql').value.trim();
    tb.sql = $('w-sql').value;
    tb.db = $('w-db').value;
    if (!sql || tb.run) return;
    tb.run = true;
    renderTabs();
    renderWb();
    try {
      const res = await api('/api/query', { method: 'POST', body: { env: envAtStart, target: tabAtStart, database: tb.db, sql } });
      tb.res = res;
      tb.hist.unshift({ sql, db: tb.db, ms: res.elapsed_ms ?? 0, ok: !!res.ok, host: res.hostname || res.container, ts: new Date().toTimeString().slice(0, 8) });
      if (tb.hist.length > 10) tb.hist.length = 10;
    } catch (e) {
      tb.res = { ok: false, error: e.message, elapsed_ms: 0 };
    } finally {
      tb.run = false;
      if (envAtStart === st.env) { renderTabs(); renderWb(); }
    }
  }

  async function inject(dataset) {
    const envAtStart = st.env;
    st.dsSeq++;
    banner('d-err', '');
    try {
      const j = await api('/api/datasets/inject', { method: 'POST', body: { dataset, env: envAtStart } });
      if (envAtStart !== st.env) return;
      st.dsSeq++;
      st.job = j;
      st.jobId = j.id;
      renderDs();
      renderJob();
      pollJob(j.id);
    } catch (e) { if (envAtStart === st.env) { banner('d-err', e.message); toast(e.message, 'err'); } }
  }

  function pollJob(id) {
    clearInterval(st.jpoll);
    st.jpoll = setInterval(async () => {
      try {
        const j = await api(`/api/jobs/${encodeURIComponent(id)}`);
        if (st.jobId !== id) return;
        st.job = j;
        renderJob();
        if (j.status !== 'running') {
          clearInterval(st.jpoll);
          st.jpoll = null;
          toast(`${j.dataset}: ${j.status}`, j.status === 'succeeded' ? 'ok' : 'err');
          await Promise.all([refreshDs(), refreshStatus()]);
        }
      } catch (e) {
        clearInterval(st.jpoll);
        st.jpoll = null;
        banner('d-err', e.message);
      }
    }, 1200);
  }

  function renderPresets() {
    $('w-pre').replaceChildren(...presetsFor(st.status && st.status.engine).map(([k, sql, tip], i) => {
      const b = el('button', 'btn sm', t(k));
      b.type = 'button'; b.dataset.pre = String(i); b.dataset.sql = sql;
      if (tip) b.dataset.tip = tip;
      return b;
    }));
  }
  onLangSync = () => {
    renderPresets();
    renderTabs();
    renderDbs();
    renderWb();
    renderDs();
    renderJob();
  };
  onStatusSync = () => {
    renderPresets();
    const changed = renderTabs();
    renderDbs();
    if (changed) renderWb();
    renderDs();
  };
  onManualRefresh = () => { loadSolutions(); return refreshDs(); };

  // Listen for cross-module open-sql requests across all catalog environments.
  window.addEventListener('mdb:open-sql', async (e) => {
    e.stopImmediatePropagation();
    showView('workbench');
    const d = e.detail || {}, id = d.target || d.container;
    if (d.env && d.env !== st.env) await selectEnv(d.env);
    if (d.env && d.env !== st.env) return;
    if (id) {
      if (d.sql) tabOf(id).sql = d.sql;
      openSqlTab(id);
    } else {
      if (d.sql && st.tab) tabOf(st.tab).sql = d.sql;
      renderWb();
    }
  });

  document.addEventListener('click', (e) => {
    const el = e.target.closest('[data-tab],[data-pre],[data-h],[data-inj],#d-ref,#w-run');
    if (!el) return;
    if (el.dataset.tab) { st.tab = el.dataset.tab; renderTabs(); renderDbs(); return renderWb(); }
    if (el.dataset.pre && st.tab) {
      const sql = el.dataset.sql;
      if (sql) { tabOf(st.tab).sql = sql; $('w-sql').value = sql; $('w-sql').focus(); }
      return;
    }
    if (el.dataset.h && st.tab) {
      const tb = tabOf(st.tab), h = tb.hist[+el.dataset.h];
      if (h) { tb.sql = h.sql; tb.db = h.db || ''; renderDbs(); renderWb(); }
      return;
    }
    if (el.dataset.inj && !el.disabled) return inject(el.dataset.inj);
    if (el.id === 'd-ref') return refreshDs();
    if (el.id === 'w-run') return runQuery();
  });
  $('w-sql').addEventListener('input', (e) => { if (st.tab) tabOf(st.tab).sql = e.target.value; });
  $('w-sql').addEventListener('keydown', (e) => { if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') { e.preventDefault(); runQuery(); } });
  $('w-db').addEventListener('change', (e) => { if (st.tab) tabOf(st.tab).db = e.target.value; });

  applyLang();
  refreshStatus();
  refreshDs();
  setPoll();
})();

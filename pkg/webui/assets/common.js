// Shared pure Web UI utilities exposed as window.MDBCommon.
(() => {
  'use strict';

  const ESC_MAP = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };

  // Escape HTML special characters for safe attribute or text interpolation.
  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, (c) => ESC_MAP[c]);
  }

  // Format a byte count into human-readable binary units.
  function fmtBytes(n) {
    let x = Number(n);
    if (!Number.isFinite(x) || x <= 0) return '0 B';
    const u = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    while (x >= 1024 && i < u.length - 1) { x /= 1024; i += 1; }
    return (i === 0 ? x.toFixed(0) : x.toFixed(x >= 100 ? 0 : 1)) + ' ' + u[i];
  }

  // Format a duration in seconds as compact s / m / h text.
  function fmtDur(sec) {
    const s = Number(sec);
    if (!Number.isFinite(s) || s <= 0) return '0s';
    if (s < 60) return s + 's';
    if (s < 3600) return Math.floor(s / 60) + 'm ' + (s % 60) + 's';
    return Math.floor(s / 3600) + 'h ' + Math.floor((s % 3600) / 60) + 'm';
  }

  // Apply i18n translations for text and placeholder attributes, snapshotting English defaults.
  function applyI18nAttrs(root, textAttr, phAttr, frDict, isFr) {
    if (!root || typeof root.querySelectorAll !== 'function') return;
    const dict = frDict || {};
    if (textAttr) {
      root.querySelectorAll('[' + textAttr + ']').forEach((n) => {
        if (n.dataset.en === undefined) n.dataset.en = n.textContent;
        const key = n.getAttribute(textAttr);
        n.textContent = isFr ? (dict[key] || n.dataset.en) : n.dataset.en;
      });
    }
    if (phAttr) {
      root.querySelectorAll('[' + phAttr + ']').forEach((n) => {
        if (n.dataset.enPh === undefined) n.dataset.enPh = n.placeholder;
        const key = n.getAttribute(phAttr);
        n.placeholder = isFr ? (dict[key] || n.dataset.enPh) : n.dataset.enPh;
      });
    }
  }

  const host = typeof window !== 'undefined' ? window : globalThis;
  host.MDBCommon = Object.freeze({ esc, fmtBytes, fmtDur, applyI18nAttrs });
})();

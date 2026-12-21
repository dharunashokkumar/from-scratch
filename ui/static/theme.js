/* Theme choice (system / light / dark). Loaded without defer so the stored
 * choice applies before the first paint. The footer button cycles it. */
(function () {
  'use strict';
  var KEY = 'fs-theme';
  var root = document.documentElement;
  function get() {
    try { return localStorage.getItem(KEY) || 'system'; } catch (_) { return 'system'; }
  }
  function apply(t) {
    if (t === 'light' || t === 'dark') root.setAttribute('data-theme', t);
    else root.removeAttribute('data-theme');
  }
  apply(get());

  var order = ['system', 'light', 'dark'];
  function label(b) { b.textContent = 'Theme: ' + get(); }
  document.addEventListener('DOMContentLoaded', function () {
    var b = document.querySelector('[data-theme-toggle]');
    if (!b) return;
    label(b);
    b.addEventListener('click', function () {
      var next = order[(order.indexOf(get()) + 1) % order.length];
      try {
        if (next === 'system') localStorage.removeItem(KEY);
        else localStorage.setItem(KEY, next);
      } catch (_) { /* storage blocked: apply for this page only */ }
      apply(next);
      b.textContent = 'Theme: ' + next;
    });
  });
})();

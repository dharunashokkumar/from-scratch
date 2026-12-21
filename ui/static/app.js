/* from-scratch UI script (no build step, CSP script-src 'self').
 *
 * 1. Copy buttons: <button data-copy="text">.
 * 2. A tiny fallback for the htmx subset the templates use, active only when
 *    real htmx is not loaded (drop htmx.min.js + sse.js into ui/static and
 *    the layout includes them; this file then stands down):
 *      - <form hx-post="url" hx-target="#id|this|closest sel" hx-swap="innerHTML|beforeend|outerHTML">
 *      - <body hx-headers='{"X-CSRF-Token":"..."}'> sent with every request
 *      - SSE: <div sse-connect="url" sse-close="done"> with children
 *        <el sse-swap="event" hx-swap="beforeend|innerHTML">
 */
(function () {
  'use strict';

  document.addEventListener('click', function (e) {
    var b = e.target.closest && e.target.closest('[data-copy]');
    if (!b) return;
    var text = b.getAttribute('data-copy');
    var label = b.textContent;
    function done() {
      b.textContent = 'Copied';
      setTimeout(function () { b.textContent = label; }, 1500);
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done, function () {});
    }
  });

  if (window.htmx) return;

  function baseHeaders() {
    var h = { 'HX-Request': 'true' };
    var raw = document.body.getAttribute('hx-headers');
    if (raw) {
      try {
        var o = JSON.parse(raw);
        Object.keys(o).forEach(function (k) { h[k] = o[k]; });
      } catch (_) { /* ignore */ }
    }
    return h;
  }

  function resolveTarget(el) {
    var sel = el.getAttribute('hx-target');
    if (!sel || sel === 'this') return el;
    if (sel.indexOf('closest ') === 0) return el.closest(sel.slice(8));
    return document.querySelector(sel);
  }

  function swap(target, html, mode) {
    if (!target) return;
    mode = mode || 'innerHTML';
    if (mode === 'outerHTML') {
      var tmp = document.createElement('div');
      tmp.innerHTML = html;
      var nodes = Array.prototype.slice.call(tmp.childNodes);
      target.replaceWith.apply(target, nodes);
      nodes.forEach(function (n) { if (n.nodeType === 1) process(n); });
      return;
    }
    if (mode === 'beforeend') {
      target.insertAdjacentHTML('beforeend', html);
    } else {
      target.innerHTML = html;
    }
    process(target);
  }

  function notice(target, text) {
    if (!target) return;
    var p = document.createElement('p');
    p.className = 'notice no';
    p.textContent = text;
    target.innerHTML = '';
    target.appendChild(p);
  }

  document.addEventListener('submit', function (e) {
    var form = e.target;
    var url = form.getAttribute && form.getAttribute('hx-post');
    if (!url) return;
    e.preventDefault();
    var fd;
    try {
      fd = new FormData(form, e.submitter || undefined);
    } catch (_) {
      fd = new FormData(form);
      if (e.submitter && e.submitter.name) fd.append(e.submitter.name, e.submitter.value);
    }
    var body = new URLSearchParams();
    fd.forEach(function (v, k) { if (typeof v === 'string') body.append(k, v); });
    var target = resolveTarget(form);
    var buttons = Array.prototype.slice.call(form.querySelectorAll('button'));
    buttons.forEach(function (b) { b.disabled = true; });
    form.classList.add('busy');
    var h = baseHeaders();
    h['Content-Type'] = 'application/x-www-form-urlencoded';
    fetch(url, { method: 'POST', headers: h, body: body, credentials: 'same-origin' })
      .then(function (r) {
        return r.text().then(function (t) { return { r: r, text: t }; });
      })
      .then(function (res) {
        if (res.r.redirected) { window.location.assign(res.r.url); return; }
        if (!res.r.ok) {
          notice(target, res.r.status === 403
            ? 'This form has expired. Reload the page and try again.'
            : 'That did not work (error ' + res.r.status + '). Try again.');
          return;
        }
        swap(target, res.text, form.getAttribute('hx-swap'));
      })
      .catch(function () { notice(target, 'Network error. Check your connection and try again.'); })
      .then(function () {
        buttons.forEach(function (b) { b.disabled = false; });
        form.classList.remove('busy');
      });
  });

  function connect(el) {
    if (el._fsES || typeof EventSource === 'undefined') return;
    var es = new EventSource(el.getAttribute('sse-connect'));
    el._fsES = es;
    var targets = Array.prototype.slice.call(el.querySelectorAll('[sse-swap]'));
    targets.forEach(function (t) {
      t.getAttribute('sse-swap').split(',').forEach(function (name) {
        es.addEventListener(name.trim(), function (ev) {
          if (!document.body.contains(el)) { es.close(); return; }
          swap(t, ev.data, t.getAttribute('hx-swap'));
          if (t.tagName === 'PRE') t.scrollTop = t.scrollHeight;
        });
      });
    });
    var closeOn = el.getAttribute('sse-close');
    if (closeOn) es.addEventListener(closeOn, function () { es.close(); });
  }

  function process(root) {
    if (!root || !root.querySelectorAll) return;
    if (root.matches && root.matches('[sse-connect]')) connect(root);
    Array.prototype.forEach.call(root.querySelectorAll('[sse-connect]'), connect);
  }

  process(document.body);
})();

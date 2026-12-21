/* Browser practice sets (loaded only on /lessons/{id}/practice).
 *
 * The server owns the clock: it renders the seconds left for the whole set
 * and the open section, refuses late answers and submits at the deadline.
 * This file only shows the countdown, one question at a time, saves answers
 * without a page load, and at zero saves what is typed and then submits (or
 * reloads into the next section). Without JS the page still works: every
 * question of the open section is listed with its own Save button.
 */
(function () {
  'use strict';

  var root = document.querySelector('[data-practice]');
  if (!root) return;

  var t0 = Date.now();
  var allEnd = t0 + Number(root.getAttribute('data-remaining')) * 1000;
  var secEnd = t0 + Number(root.getAttribute('data-section-remaining')) * 1000;
  var isLast = root.hasAttribute('data-last');
  var clockAll = root.querySelector('[data-clock="all"]');
  var clockSec = root.querySelector('[data-clock="section"]');
  var submitForm = root.querySelector('form[data-submit]');
  var answeredEl = root.querySelector('[data-answered]');
  var finishing = false;

  function headers() {
    var h = { 'HX-Request': 'true', 'Content-Type': 'application/x-www-form-urlencoded' };
    try {
      var o = JSON.parse(document.body.getAttribute('hx-headers') || '{}');
      Object.keys(o).forEach(function (k) { h[k] = o[k]; });
    } catch (_) { /* ignore */ }
    return h;
  }

  function fmt(ms) {
    var s = Math.max(0, Math.ceil(ms / 1000));
    var m = Math.floor(s / 60);
    var h = Math.floor(m / 60);
    var ss = String(s % 60).padStart(2, '0');
    if (h > 0) return h + ':' + String(m % 60).padStart(2, '0') + ':' + ss;
    return m + ':' + ss;
  }

  // ---- one question at a time ----
  var cards = Array.prototype.slice.call(root.querySelectorAll('.pr-q'));
  var links = Array.prototype.slice.call(root.querySelectorAll('.pr-nav a'));
  root.classList.add('js');
  cards.forEach(function (c) {
    var step = c.querySelector('.pr-step');
    if (step) step.hidden = false;
  });

  function show(n, focus) {
    var found = false;
    cards.forEach(function (c) {
      var on = c.getAttribute('data-n') === String(n);
      c.classList.toggle('on', on);
      if (on) found = true;
    });
    if (!found && cards.length) return show(cards[0].getAttribute('data-n'), focus);
    links.forEach(function (a) {
      if (a.getAttribute('data-goto') === String(n)) a.setAttribute('aria-current', 'true');
      else a.removeAttribute('aria-current');
    });
    if (history.replaceState) history.replaceState(null, '', '#q' + n);
    if (focus) {
      var card = root.querySelector('.pr-q.on');
      var input = card && card.querySelector('input[type=text], input[type=radio]:checked, input[type=radio]');
      if (input) input.focus({ preventScroll: true });
    }
  }

  root.addEventListener('click', function (e) {
    var a = e.target.closest && e.target.closest('[data-goto]');
    if (!a || !root.contains(a)) return;
    e.preventDefault();
    show(a.getAttribute('data-goto'), true);
  });

  var first = (location.hash.match(/^#q(\d+)$/) || [])[1];
  if (!first) {
    var open = links.filter(function (a) { return !a.classList.contains('answered'); })[0];
    first = open ? open.getAttribute('data-goto') : (cards[0] && cards[0].getAttribute('data-n'));
  }
  if (first) show(first, false);

  // ---- saving ----
  function countAnswered() {
    var n = Number(answeredEl ? answeredEl.textContent : 0);
    return isNaN(n) ? 0 : n;
  }

  function markAnswered(n, on) {
    links.forEach(function (a) {
      if (a.getAttribute('data-goto') !== String(n)) return;
      var was = a.classList.contains('answered');
      a.classList.toggle('answered', on);
      a.setAttribute('aria-label', 'Question ' + n + (on ? ', answered' : ''));
      if (answeredEl && was !== on) answeredEl.textContent = String(countAnswered() + (on ? 1 : -1));
    });
  }

  function save(form, clear) {
    var status = form.querySelector('.pr-status');
    var body = new URLSearchParams();
    new FormData(form).forEach(function (v, k) { if (typeof v === 'string') body.append(k, v); });
    if (clear) {
      body.set('clear', '1');
      body.set('answer', '');
    }
    var n = form.querySelector('input[name=n]').value;
    var empty = clear || !(body.get('answer') || '').trim();
    if (status) status.textContent = 'Saving...';
    return fetch(form.getAttribute('action'), { method: 'POST', headers: headers(), body: body, credentials: 'same-origin' })
      .then(function (r) {
        return r.text().then(function (t) { return { r: r, text: t }; });
      })
      .then(function (res) {
        if (res.r.ok) {
          delete form.dataset.dirty;
          if (status) status.innerHTML = res.text;
          if (clear) {
            Array.prototype.forEach.call(form.querySelectorAll('input[name=answer]'), function (i) {
              if (i.type === 'radio') i.checked = false; else i.value = '';
            });
          }
          markAnswered(n, !empty);
          return true;
        }
        if (status) {
          status.textContent = res.r.status === 403
            ? 'This form has expired. Reload the page.'
            : 'Not saved.';
        }
        if (res.r.headers.get('X-Practice-Reload') && !finishing) {
          var holder = document.createElement('div');
          holder.innerHTML = res.text;
          if (status) status.textContent = holder.textContent.trim() || 'Not saved.';
          setTimeout(function () { location.reload(); }, 1500);
        }
        return false;
      })
      .catch(function () {
        if (status) status.textContent = 'Not saved: network error. Try again.';
        return false;
      });
  }

  root.addEventListener('input', function (e) {
    var form = e.target.closest && e.target.closest('form[data-save]');
    if (form) form.dataset.dirty = '1';
  });

  // an option is saved as soon as it is picked
  root.addEventListener('change', function (e) {
    if (e.target.type !== 'radio') return;
    var form = e.target.closest('form[data-save]');
    if (form) save(form, false);
  });

  root.addEventListener('submit', function (e) {
    var form = e.target;
    var msg = form.getAttribute('data-confirm');
    if (msg) {
      if (finishing) return;
      if (!window.confirm(msg)) { e.preventDefault(); return; }
      finishing = true;
      e.preventDefault();
      saveDirty().then(function () { HTMLFormElement.prototype.submit.call(form); });
      return;
    }
    if (!form.hasAttribute('data-save')) return;
    e.preventDefault();
    var clear = e.submitter && e.submitter.name === 'clear';
    var next = form.querySelector('input[name=next]');
    save(form, clear).then(function (ok) {
      if (ok && !clear && next) show(next.value, true);
    });
  });

  function saveDirty() {
    var dirty = Array.prototype.slice.call(root.querySelectorAll('form[data-save][data-dirty]'));
    return Promise.all(dirty.map(function (f) { return save(f, false); }));
  }

  // ---- countdown ----
  function finish(reload) {
    if (finishing) return;
    finishing = true;
    saveDirty().then(function () {
      if (reload) location.reload();
      else if (submitForm) HTMLFormElement.prototype.submit.call(submitForm);
      else location.reload();
    });
  }

  function tick() {
    var now = Date.now();
    if (clockAll) {
      clockAll.textContent = fmt(allEnd - now);
      clockAll.classList.toggle('low', allEnd - now <= 60000);
    }
    if (clockSec) {
      clockSec.textContent = fmt(secEnd - now);
      clockSec.classList.toggle('low', secEnd - now <= 60000);
    }
    if (now >= allEnd) { finish(false); return; }
    if (now >= secEnd) { finish(!isLast); return; }
    setTimeout(tick, 250);
  }
  tick();
})();

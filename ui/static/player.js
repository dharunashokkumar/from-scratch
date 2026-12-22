/* The lesson player: one card at a time, answers checked by the server.
 *
 * Without this script the page is a plain form: every card is visible, each
 * question has its own check button and the last button finishes the part.
 * The page never holds the right answers; they come back after a check.
 */
(function () {
  'use strict';
  var form = document.querySelector('[data-player]');
  if (!form || !window.fetch) return;

  var mode = form.dataset.mode;
  var quiz = form.dataset.kind === 'quiz';
  var cards = Array.prototype.slice.call(form.querySelectorAll('[data-card]'));
  var next = form.querySelector('[data-next]');
  var back = form.querySelector('[data-back]');
  var sheet = form.querySelector('[data-sheet]');
  var bar = form.querySelector('[data-bar]');
  var count = form.querySelector('[data-count-label]');
  var end = form.querySelector('[data-end]');
  var csrf = (form.querySelector('[name=csrf]') || {}).value || '';
  var calm = window.matchMedia('(prefers-reduced-motion: reduce)');
  if (!cards.length || !next || !sheet) return;

  var queue = cards.slice();   // cards still to show, the current one first
  var seen = [];               // read cards behind us, for the back button
  var state = 'read';          // read | ask | checked | busy | end
  var cur = null;
  var done = 0;

  form.classList.add('js');
  next.hidden = false;

  function h(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

  // ------------------------------------------------------------ answers

  function hidden(card) {
    var name = 'a' + card.dataset.n;
    var i = card.querySelector('input[type=hidden][name="' + name + '"]');
    if (!i) { i = h('input'); i.type = 'hidden'; i.name = name; card.appendChild(i); }
    return i;
  }

  // "Tap in the right order": two rows of chips instead of the select boxes.
  function buildOrder(card) {
    var list = card.querySelector('[data-order]');
    var out = hidden(card), picked = [];
    var opts = Array.prototype.slice.call(list.querySelector('select').options, 1);
    var box = h('div', 'tap-order');
    var top = h('ol', 'tap-line'), pool = h('div', 'tap-pool');
    top.setAttribute('aria-label', 'Your order');
    var chips = opts.map(function (o, i) {
      var b = h('button', 'chip', o.textContent);
      b.type = 'button';
      b.addEventListener('click', function () {
        if (state !== 'ask') return;
        var at = picked.indexOf(i);
        if (at < 0) picked.push(i); else picked.splice(at, 1);
        draw();
        chips[i].focus();
      });
      return b;
    });
    function draw() {
      top.replaceChildren();
      pool.replaceChildren();
      picked.forEach(function (i) { var li = h('li'); li.appendChild(chips[i]); top.appendChild(li); });
      chips.forEach(function (b, i) { if (picked.indexOf(i) < 0) pool.appendChild(b); });
      out.value = picked.length === chips.length ? picked.join(',') : '';
      ready();
    }
    box.append(top, pool);
    list.replaceWith(box);
    card.reset = function () { picked = []; draw(); };
    draw();
  }

  // "Tap the pairs": pick one on the left, then its partner on the right.
  function buildMatch(card) {
    var list = card.querySelector('[data-match]');
    var out = hidden(card), sel = null, pair = {};
    var left = Array.prototype.map.call(list.querySelectorAll('label'), function (l) { return l.textContent; });
    var right = Array.prototype.slice.call(list.querySelector('select').options, 1).map(function (o) { return o.textContent; });
    var box = h('div', 'tap-match'), a = h('div'), b = h('div');
    function chip(text, side, i) {
      var c = h('button', 'chip');
      c.type = 'button';
      c.append(h('span', 'tag-n'), h('span', '', text));
      c.addEventListener('click', function () { if (state === 'ask') tap(side, i); });
      return c;
    }
    var ls = left.map(function (t, i) { return chip(t, 'l', i); });
    var rs = right.map(function (t, i) { return chip(t, 'r', i); });
    function owner(r) { for (var k in pair) if (pair[k] === r) return +k; return -1; }
    function tap(side, i) {
      if (side === 'l' && pair[i] !== undefined) { delete pair[i]; sel = null; }
      else if (side === 'r' && owner(i) >= 0) { delete pair[owner(i)]; sel = null; }
      else if (sel && sel.side !== side) {
        if (side === 'l') pair[i] = sel.i; else pair[sel.i] = i;
        sel = null;
      } else sel = sel && sel.side === side && sel.i === i ? null : { side: side, i: i };
      draw();
    }
    function mark(c, n, on) {
      c.classList.toggle('sel', on);
      c.setAttribute('aria-pressed', on ? 'true' : 'false');
      if (n) c.dataset.pair = n; else delete c.dataset.pair;
      c.firstChild.textContent = n || '';
    }
    function draw() {
      ls.forEach(function (c, i) { mark(c, pair[i] !== undefined ? i + 1 : 0, !!sel && sel.side === 'l' && sel.i === i); });
      rs.forEach(function (c, i) { mark(c, owner(i) + 1, !!sel && sel.side === 'r' && sel.i === i); });
      var full = Object.keys(pair).length === ls.length;
      out.value = full ? ls.map(function (_, i) { return pair[i]; }).join(',') : '';
      ready();
    }
    ls.forEach(function (c) { a.appendChild(c); });
    rs.forEach(function (c) { b.appendChild(c); });
    box.append(a, b);
    list.replaceWith(box);
    card.reset = function () { pair = {}; sel = null; draw(); };
    draw();
  }

  function raw(card) {
    if (card.querySelector('.tap-order, .tap-match')) return hidden(card).value;
    var r = card.querySelector('input[type=radio]:checked');
    if (r) return r.value;
    var t = card.querySelector('input.short');
    return t ? t.value.trim() : '';
  }

  function ready() {
    if (state === 'ask' && cur) next.disabled = !raw(cur);
  }

  cards.forEach(function (card) {
    if (!card.dataset.ex) return;
    if (card.dataset.type === 'order') buildOrder(card);
    if (card.dataset.type === 'match') buildMatch(card);
    card.addEventListener('change', function () {
      var blank = card.querySelector('[data-blank]');
      var r = card.querySelector('input[type=radio]:checked');
      if (blank && r) { blank.textContent = r.closest('label').querySelector('.ct').textContent; blank.classList.add('full'); }
      ready();
    });
    card.addEventListener('input', ready);
  });

  // ------------------------------------------------------------ moving on

  function progress() {
    var f = done / cards.length;
    if (bar) {
      bar.firstElementChild.style.transform = 'scaleX(' + f + ')';
      bar.setAttribute('aria-valuenow', done);
    }
    if (count) count.textContent = Math.min(done + 1, cards.length) + ' of ' + cards.length;
  }

  function show(card, focus, backwards) {
    cur = card;
    cards.forEach(function (c) { c.classList.toggle('on', c === card); });
    card.classList.toggle('from-left', !!backwards);
    sheet.replaceChildren();
    form.classList.remove('is-yes', 'is-no', 'is-off');
    if (card.dataset.ex) {
      state = 'ask';
      next.textContent = 'Check';
      card.inert = false;
      ready();
    } else {
      state = 'read';
      next.textContent = 'Continue';
      next.disabled = false;
    }
    if (back) back.hidden = !seen.length || state !== 'read';
    progress();
    if (focus) {
      window.scrollTo(0, 0);
      card.focus({ preventScroll: true });
    }
  }

  function advance() {
    var c = queue.shift();
    if (!c.dataset.ex) seen.push(c); else seen = [];
    done++;
    remember();
    if (queue.length) show(queue[0], true); else finish();
  }

  function goBack() {
    if (!seen.length || state !== 'read') return;
    queue.unshift(seen.pop());
    done--;
    show(queue[0], true, true);
  }

  function post(url, body) {
    return fetch(url, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Accept': 'application/json', 'X-CSRF-Token': csrf, 'Content-Type': 'application/x-www-form-urlencoded' },
      body: body
    }).then(function (r) {
      if (!r.ok) { var e = new Error('http'); e.code = r.status; throw e; }
      if (r.redirected) { var x = new Error('signed out'); x.code = 401; throw x; }
      return r.json();
    });
  }

  function trouble(e, again) {
    state = again;
    next.disabled = false;
    next.textContent = 'Try again';
    form.classList.add('is-off');
    var text = 'No connection. Nothing is lost: check your internet and try again.';
    if (e && e.code === 429) text = 'That was fast. Wait a few seconds and try again.';
    else if (e && (e.code === 401 || e.code === 403)) text = 'You were signed out. Reload the page and sign in again.';
    else if (e && e.code) text = 'The site had a problem. Try again in a moment.';
    sheet.replaceChildren(h('p', 'v-off', text));
  }

  function check() {
    var card = cur, value = raw(card);
    if (!value || state === 'busy') return;
    state = 'busy';
    next.disabled = true;
    post(form.dataset.check, new URLSearchParams({ id: card.dataset.ex, raw: value })).then(function (res) {
      state = 'checked';
      form.classList.remove('is-off');
      form.classList.add(res.ok ? 'is-yes' : 'is-no');
      sheet.innerHTML = res.html; // built and escaped by our own server
      card.inert = true;
      var r = card.querySelector('input[type=radio]:checked');
      if (r) r.closest('label').classList.add(res.ok ? 'good' : 'bad');
      if (!res.ok) {
        card.querySelectorAll('label.choice').forEach(function (l) {
          if (l.querySelector('.ct').textContent === res.want) l.classList.add('good');
        });
      }
      card.classList.add(res.ok ? 'was-ok' : 'was-no');
      if (mode === 'sample') {
        next.textContent = 'Go on with the first part';
      } else {
        next.textContent = 'Continue';
        // A missed question comes back at the end, until it is right.
        if (!res.ok && !quiz) { card.dataset.again = '1'; queue.push(card); }
      }
      next.disabled = false;
      next.focus({ preventScroll: true });
    }).catch(function (e) { trouble(e, 'ask'); });
  }

  function resetCard(card) {
    card.classList.remove('was-ok', 'was-no');
    card.querySelectorAll('.good, .bad').forEach(function (l) { l.classList.remove('good', 'bad'); });
    card.querySelectorAll('input[type=radio]').forEach(function (r) { r.checked = false; });
    var t = card.querySelector('input.short');
    if (t) t.value = '';
    var b = card.querySelector('[data-blank]');
    if (b) { b.textContent = ''; b.classList.remove('full'); }
    if (card.reset) card.reset();
  }

  function press() {
    if (state === 'busy' || next.disabled) return;
    if (state === 'ask') return check();
    if (state === 'checked') {
      if (mode === 'sample') { location.href = '/try'; return; }
      var missed = cur.dataset.again === '1';
      if (missed) {
        var c = queue.shift();       // it is also the last one in the queue
        delete c.dataset.again;
        remember();
        resetCard(c);
        seen = [];
        show(queue[0], true);
        return;
      }
      return advance();
    }
    if (state === 'read') return advance();
    if (state === 'end') return finish();
  }

  function finish() {
    state = 'busy';
    next.disabled = true;
    done = cards.length;
    progress();
    if (!form.dataset.done) return over(null);
    post(form.dataset.done, new URLSearchParams(new FormData(form))).then(function (res) {
      over(res.html);
    }).catch(function (e) { trouble(e, 'end'); });
  }

  function over(html) {
    forget();
    if (html !== null) end.innerHTML = html;
    cards.forEach(function (c) { c.classList.remove('on'); });
    form.classList.remove('is-yes', 'is-no', 'is-off');
    form.classList.add('is-over');
    state = 'over';
    window.scrollTo(0, 0);
    var go = end.querySelector('[data-go]');
    if (go) go.focus({ preventScroll: true });
    end.querySelectorAll('[data-count]').forEach(function (n) {
      var to = +n.dataset.count, t0 = 0;
      if (calm.matches || !to) return;
      requestAnimationFrame(function step(t) {
        t0 = t0 || t;
        var f = Math.min(1, (t - t0) / 600);
        n.textContent = '+' + Math.round(to * f);
        if (f < 1) requestAnimationFrame(step);
      });
    });
  }

  // ------------------------------------------------------------ place in the part

  var KEY = form.dataset.key ? 'fs-place:' + form.dataset.key : '';
  function remember() {
    if (!KEY || quiz) return;
    try { if (queue.length) localStorage.setItem(KEY, queue.map(function (c) { return cards.indexOf(c); }).join(',')); } catch (_) { /* storage blocked */ }
  }
  function forget() {
    try { if (KEY) localStorage.removeItem(KEY); } catch (_) { /* storage blocked */ }
  }
  if (KEY && !quiz) {
    try {
      var left = (localStorage.getItem(KEY) || '').split(',').map(function (i) { return cards[parseInt(i, 10)]; });
      if (left.length < cards.length && left.every(Boolean)) {
        queue = left.filter(function (c, i) { return left.indexOf(c) === i; });
        done = cards.length - queue.length;
      }
    } catch (_) { /* storage blocked */ }
  }

  // ------------------------------------------------------------ input

  next.addEventListener('click', press);
  if (back) back.addEventListener('click', goBack);
  form.addEventListener('submit', function (e) { e.preventDefault(); press(); });
  document.addEventListener('keydown', function (e) {
    if (e.ctrlKey || e.metaKey || e.altKey || state === 'over') return;
    if (mode === 'sample' && !form.contains(document.activeElement)) return;
    var typing = /^(TEXTAREA|SELECT)$/.test(e.target.tagName) || (e.target.tagName === 'INPUT' && e.target.type === 'text');
    if (e.key === 'Enter') {
      if (/^(A|BUTTON|SUMMARY)$/.test(e.target.tagName)) return;
      e.preventDefault();
      press();
    } else if (!typing && state === 'ask' && /^[1-9]$/.test(e.key)) {
      var o = cur.querySelectorAll('.choice input')[+e.key - 1] || null;
      if (o) { o.checked = true; o.dispatchEvent(new Event('change', { bubbles: true })); return; }
      var chips = cur.querySelectorAll('.chip');
      if (chips[+e.key - 1]) chips[+e.key - 1].click();
    }
  });

  show(queue[0], false);
})();

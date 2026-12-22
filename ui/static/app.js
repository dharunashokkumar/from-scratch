/* from-scratch UI script (no build step, CSP script-src 'self').
 *
 * 1. Copy buttons: <button data-copy="text">.
 *    The page opens at the learner's current step on the path.
 * 2. What htmx leaves to the page: buttons are off while their form is being
 *    sent, a failed request says so in the form's target, and the live tutor
 *    output stays scrolled to its end.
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

  // The path: bring the current step into view when it is far down.
  var now = document.querySelector('[data-now]');
  if (now && !location.hash && window.scrollY === 0) {
    var box = now.getBoundingClientRect();
    if (box.top > window.innerHeight * 1.4) now.scrollIntoView({ block: 'center', behavior: 'auto' });
  }

  function buttons(e, off) {
    var form = e.detail.elt;
    if (!form || form.tagName !== 'FORM') return;
    Array.prototype.forEach.call(form.querySelectorAll('button'), function (b) { b.disabled = off; });
  }
  document.addEventListener('htmx:beforeRequest', function (e) { buttons(e, true); });
  document.addEventListener('htmx:afterRequest', function (e) { buttons(e, false); });

  function notice(target, text) {
    if (!target) return;
    var p = document.createElement('p');
    p.className = 'notice no';
    p.textContent = text;
    target.replaceChildren(p);
  }

  // 409 is a refusal with its own message (a fragment): show it.
  document.addEventListener('htmx:beforeSwap', function (e) {
    if (e.detail.xhr.status === 409) {
      e.detail.shouldSwap = true;
      e.detail.isError = false;
    }
  });
  document.addEventListener('htmx:responseError', function (e) {
    var code = e.detail.xhr.status;
    notice(e.detail.target, code === 403
      ? 'This form has expired. Reload the page and try again.'
      : 'That did not work (error ' + code + '). Try again.');
  });
  document.addEventListener('htmx:sendError', function (e) {
    notice(e.detail.target, 'Network error. Check your connection and try again.');
  });

  // When a stream breaks for good the extension opens a new one, and the
  // server sends the text again from where the page started: go back to that.
  var streams = new WeakMap();
  document.addEventListener('htmx:sseOpen', function (e) {
    var pre = e.target.querySelector('pre[sse-swap]');
    if (!pre) return;
    var s = streams.get(e.target);
    if (!s) streams.set(e.target, { source: e.detail.source, text: pre.textContent });
    else if (s.source !== e.detail.source) {
      s.source = e.detail.source;
      pre.textContent = s.text;
    }
  });
  document.addEventListener('htmx:sseMessage', function (e) {
    if (e.target.tagName === 'PRE') e.target.scrollTop = e.target.scrollHeight;
  });
})();

/* The welcome questions, one screen at a time. Without this script all of
 * them are on one page. */
(function () {
  'use strict';
  var form = document.querySelector('[data-steps]');
  if (!form) return;
  try {
    var tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (tz) form.querySelector('[data-tz]').value = tz;
  } catch (_) { /* keep the default */ }

  var steps = form.querySelectorAll('[data-step]');
  var next = form.querySelector('[data-next]');
  var back = form.querySelector('[data-back]');
  var send = form.querySelector('[data-submit]');
  var bar = form.querySelector('[data-bar] span');
  var at = form.querySelector('[role=alert]') ? 1 : 0;
  form.classList.add('js');
  function show(focus) {
    steps.forEach(function (s, i) { s.classList.toggle('on', i === at); });
    next.hidden = at === steps.length - 1;
    send.hidden = !next.hidden;
    back.hidden = at === 0;
    bar.style.transform = 'scaleX(' + (at + 1) / (steps.length + 1) + ')';
    if (focus) { window.scrollTo(0, 0); steps[at].focus({ preventScroll: true }); }
  }
  next.addEventListener('click', function () { at++; show(true); });
  back.addEventListener('click', function () { at--; show(true); });
  form.addEventListener('keydown', function (e) {
    if (e.key === 'Enter' && !next.hidden && e.target.tagName !== 'BUTTON') { e.preventDefault(); next.click(); }
  });
  show(false);
})();

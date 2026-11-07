// After Submit: reports a confirmation, field errors, a CAPTCHA challenge or an email-code step, and whether the
// form is still there. Called repeatedly until one of them shows or the wait runs out.
(rootSelector) => {
  const shown = (el) => {
    if (!el) return false;
    const r = el.getBoundingClientRect();
    const s = getComputedStyle(el);
    return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none';
  };
  const body = document.body ? document.body.innerText.slice(0, 20000) : '';
  const url = location.href;

  const confirmed =
    /thank(s| you)\b[^.\n]{0,60}\b(appl|interest|submitt)|application (has been |was )?(successfully )?(submitted|received|sent)|we('ve| have) (successfully )?received your application|successfully (submitted|applied)|your application is (in|complete)/i.test(body) ||
    /\/confirmation\b|thank[-_]?you|application[-_]?(submitted|received)|[?&]submitted=/i.test(url);

  const form = document.querySelector(rootSelector);
  const errors = form
    ? Array.from(form.querySelectorAll('.error, .field-error, .error-message, .application-error, [role="alert"], [aria-live="assertive"]'))
        .filter(shown)
        .map((e) => (e.innerText || '').trim())
        .filter((t) => t.length > 0 && t.length < 300)
        .slice(0, 5)
    : [];

  const captcha = Array.from(document.querySelectorAll('iframe')).some(
    (f) => /recaptcha\/(api2|enterprise)\/bframe|hcaptcha\.com.*(challenge|hcaptcha-challenge)|challenges\.cloudflare/.test(f.src || '') &&
      shown(f) && f.getBoundingClientRect().height > 100,
  );

  const code =
    /(security|verification|confirmation|one[- ]time) code|enter the code|we (just )?(sent|emailed) (you )?(a|an|the) (code|email|link)/i.test(body) &&
    !!document.querySelector('input[autocomplete="one-time-code"], input[name*="code" i], input[id*="code" i], input[aria-label*="code" i]');

  return JSON.stringify({ confirmed, errors, captcha, code, formGone: !shown(form), url });
}

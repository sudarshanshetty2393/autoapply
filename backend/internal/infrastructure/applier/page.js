// Reports what kind of page is open: a form, a CAPTCHA wall, a login wall or a closed job.
(rootSelector) => {
  const shown = (el) => {
    const r = el.getBoundingClientRect();
    const s = getComputedStyle(el);
    return r.width >= 100 && r.height >= 50 && s.visibility !== 'hidden' && s.display !== 'none' && s.opacity !== '0';
  };
  const frames = Array.from(document.querySelectorAll('iframe')).filter((f) => /recaptcha|hcaptcha|turnstile|challenges\.cloudflare/.test(f.src || ''));
  const challenge = frames.some((f) => shown(f) && !/size=invisible/.test(f.src) && /anchor|checkbox|turnstile|challenges\.cloudflare/.test(f.src));
  const widgets = Array.from(document.querySelectorAll('.g-recaptcha, .h-captcha, .cf-turnstile'))
    .some((w) => w.getAttribute('data-size') !== 'invisible' && shown(w));
  const interstitial = /just a moment|attention required/i.test(document.title) || !!document.querySelector('#challenge-form, #cf-challenge-running');
  const anyCaptcha = frames.length > 0 || !!document.querySelector('.g-recaptcha, .h-captcha, .cf-turnstile, script[src*=recaptcha], script[src*=hcaptcha], script[src*=turnstile]');
  const captcha = challenge || widgets || interstitial ? 'visible' : anyCaptcha ? 'invisible' : '';

  const root = document.querySelector(rootSelector);
  const controls = root ? root.querySelectorAll('input:not([type=hidden]), select, textarea').length : 0;
  const body = document.body ? document.body.innerText.slice(0, 4000) : '';
  const password = Array.from(document.querySelectorAll('input[type=password]')).some((e) => e.offsetParent !== null);
  const loginText = /(sign|log) ?in to (apply|continue)|create an account to apply/i.test(body);
  const closed = /\b404\b|not found/i.test(document.title) ||
    /no longer (accepting|available|open)|job (you are looking for )?(is )?(not found|closed|no longer)|position (has been )?(filled|closed)|couldn.?t find anything here|this job (has )?(expired|closed)/i.test(body);

  return JSON.stringify({ captcha, password, loginText, closed, hasForm: controls > 1, url: location.href });
}

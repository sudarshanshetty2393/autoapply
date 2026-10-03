// Lists the questions on an application form. Each control gets a data-aa attribute
// so Go can find it again; radio and checkbox groups become one field.
(rootSelector, maxOptions) => {
  const root = document.querySelector(rootSelector) || document.body;
  const text = (el) => (el ? (el.innerText || el.textContent || '') : '');
  const clean = (t) => (t || '').replace(/[*✱]/g, ' ').replace(/\s+/g, ' ').trim();
  const marked = (t) => /[*✱]/.test(t || '');
  const skipTypes = ['hidden', 'submit', 'button', 'reset', 'image'];

  const labelOf = (el) => {
    if (el.id) {
      const l = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
      if (l && clean(text(l))) return text(l);
    }
    const by = el.getAttribute('aria-labelledby');
    if (by) {
      const t = by.split(/\s+/).map((id) => text(document.getElementById(id))).join(' ');
      if (clean(t)) return t;
    }
    const q = el.closest('.application-question');
    if (q) {
      const l = q.querySelector('.application-label');
      if (l) return text(l);
    }
    const l = el.closest('label');
    if (l) return text(l);
    return el.getAttribute('aria-label') || el.getAttribute('placeholder') || '';
  };

  const groupLabelOf = (el) => {
    const fs = el.closest('fieldset');
    if (fs && fs.querySelector('legend')) return text(fs.querySelector('legend'));
    const q = el.closest('.application-question');
    if (q && q.querySelector('.application-label')) return text(q.querySelector('.application-label'));
    const g = el.closest('[role=radiogroup], [role=group]');
    if (g && g.getAttribute('aria-labelledby')) return text(document.getElementById(g.getAttribute('aria-labelledby')));
    return '';
  };

  // file inputs are often labelled "Attach"; look for the section label around them
  const fileLabelOf = (el) => {
    let node = el.parentElement;
    for (let i = 0; i < 6 && node; i++, node = node.parentElement) {
      for (const cand of node.querySelectorAll('[class*=label], legend, h3, h4')) {
        const t = clean(text(cand));
        if (t && !cand.contains(el) && !/^(attach|enter manually|dropbox|google drive)$/i.test(t)) return text(cand);
      }
    }
    return labelOf(el);
  };

  const optionLabel = (el) => {
    if (el.id) {
      const l = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
      if (l) return clean(text(l));
    }
    const l = el.closest('label');
    return l ? clean(text(l)) : el.value;
  };

  const fields = [];
  const groups = {};
  let n = 0;

  for (const el of root.querySelectorAll('input, select, textarea')) {
    const type = (el.getAttribute('type') || el.type || '').toLowerCase();
    if (skipTypes.includes(type) || el.disabled) continue;
    if (el.getAttribute('aria-hidden') === 'true') continue;
    if (/captcha|turnstile/i.test(el.name || '') || /captcha/i.test(el.id || '')) continue;
    if (type !== 'file' && el.offsetParent === null) continue;

    if (type === 'radio' || type === 'checkbox') {
      const key = el.name || (el.closest('fieldset') || {}).id || 'g' + n;
      let g = groups[key];
      if (!g) {
        const rawLabel = groupLabelOf(el) || (type === 'checkbox' ? labelOf(el) : '');
        g = groups[key] = {
          ref: 'f' + n++, key: '', name: el.name || '', id: el.id || '', label: clean(rawLabel),
          kind: type, inputType: type, options: [],
          required: el.required || el.getAttribute('aria-required') === 'true' ||
            (el.closest('fieldset') || { getAttribute: () => null }).getAttribute('aria-required') === 'true' || marked(rawLabel),
        };
        fields.push(g);
      }
      el.setAttribute('data-aa', g.ref);
      const option = optionLabel(el);
      el.setAttribute('data-aa-label', option);
      g.options.push(option);
      if (el.required) g.required = true;
      continue;
    }

    const rawLabel = type === 'file' ? fileLabelOf(el) : labelOf(el);
    let kind = 'text';
    if (el.tagName === 'SELECT') kind = 'select';
    else if (el.tagName === 'TEXTAREA') kind = 'textarea';
    else if (type === 'file') kind = 'file';
    else if (el.getAttribute('role') === 'combobox') kind = 'combobox';

    if (!clean(rawLabel) && !el.name && !el.id) continue;

    const ref = 'f' + n++;
    el.setAttribute('data-aa', ref);
    const options = kind === 'select'
      ? Array.from(el.options).filter((o) => o.value !== '' && clean(o.text)).map((o) => clean(o.text)).slice(0, maxOptions)
      : [];

    fields.push({
      ref, key: '', name: el.name || '', id: el.id || '', label: clean(rawLabel), kind, inputType: type, options,
      required: el.required || el.getAttribute('aria-required') === 'true' || marked(rawLabel),
    });
  }

  return JSON.stringify(fields);
}

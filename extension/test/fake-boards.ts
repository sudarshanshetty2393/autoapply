// Stand-ins for other job boards' application forms, built from the structure of their real public forms
// (Lever, Greenhouse, Ashby, Keka): the same boxes, labels and controls, with each board's dropdown behaviour.

export function lever(): void {
  document.body.innerHTML = `
  <form action="/apply" method="post">
    <ul>
      <li class="application-question resume"><label><div class="application-label">Resume/CV <span class="required">✱</span></div>
        <div class="application-field"><a class="postings-btn">ATTACH RESUME/CV<input type="file" id="resume-upload-input" name="resume"></a></div></label></li>
      <li class="application-question"><label><div class="application-label">Full name <span class="required">✱</span></div>
        <div class="application-field"><input type="text" name="name" required></div></label></li>
      <li class="application-question"><label><div class="application-label">Email <span class="required">✱</span></div>
        <div class="application-field"><input type="email" name="email" required></div></label></li>
      <li class="application-question"><label><div class="application-label">Phone <span class="required">✱</span></div>
        <div class="application-field"><input type="text" name="phone" required></div></label></li>
      <li class="application-question custom-question"><div class="application-label full-width"><div class="text">Notice Period<span class="required">✱</span></div></div>
        <div class="application-field full-width"><textarea name="cards[abc][field0]" required></textarea></div></li>
    </ul>
    <button type="button" id="btn-submit">Submit application</button>
  </form>`
}

export function greenhouse(): void {
  document.body.innerHTML = `
  <form class="application--form">
    <div class="application--questions">
      <div class="field-wrapper"><label for="first_name">First Name<span>*</span></label><input id="first_name" type="text" aria-required="true"></div>
      <div class="field-wrapper"><label for="country">Country<span>*</span></label>
        <div class="select__control"><div class="select__value-container"><input id="country" type="text" role="combobox" aria-controls="react-select-country-listbox" data-options="India|Indonesia|Ireland"></div></div></div>
      <div class="field-wrapper phone-input">
        <div class="select"><input type="text" role="combobox" aria-label="Search" data-options="India +91|Indonesia +62"></div>
        <label for="phone">Phone<span>*</span></label><input id="phone" type="tel" aria-required="true"></div>
      <div class="field-wrapper"><div class="file-upload"><div id="upload-label-resume" class="label">Resume/CV<span>*</span></div>
        <div class="button-container"><button type="button">Attach</button><input id="resume" type="file"></div></div></div>
      <div class="field-wrapper"><div class="file-upload"><div class="label">Cover Letter</div>
        <div class="button-container"><button type="button">Attach</button><input id="cover_letter" type="file"></div></div></div>
      <div class="field-wrapper"><fieldset class="checkbox"><legend>How did you hear about Twilio?*</legend>
        <div><input type="checkbox" id="q1_a" name="q1[]"><label for="q1_a">Careers Website</label></div>
        <div><input type="checkbox" id="q1_b" name="q1[]"><label for="q1_b">LinkedIn</label></div></fieldset></div>
      <div class="field-wrapper"><fieldset class="checkbox"><legend>By checking this box, I confirm I have read the notice*</legend>
        <div><input type="checkbox" id="q2_a" name="q2[]"><label for="q2_a">Acknowledge</label></div></fieldset></div>
    </div>
    <div class="application--submit"><button type="submit">Submit application</button></div>
  </form>`
  wireComboboxes()
}

export function ashby(): void {
  document.body.innerHTML = `
  <div class="ashby-application-form-autofill-input-root"><input type="file"></div>
  <form>
    <div class="_fieldEntry_1 ashby-application-form-field-entry"><label class="_heading_1" for="_systemfield_name">Full Name<span>*</span></label>
      <input id="_systemfield_name" name="_systemfield_name" type="text" required></div>
    <div class="_fieldEntry_1 ashby-application-form-field-entry"><label class="_heading_1 _required_1">Have you worked at Snowflake in the past?</label>
      <div class="_container_1svni_28 _yesno_1"><button type="button" class="_option_1">Yes</button><button type="button" class="_option_1">No</button></div>
      <input type="checkbox" name="hidden_backing" style="display:none"></div>
    <div class="_fieldEntry_1 ashby-application-form-field-entry"><label class="_heading_1">Location</label>
      <div class="_inputContainer"><input type="text" role="combobox" aria-autocomplete="list" data-options="Bengaluru, Karnataka, India|Bengaluru Rural"></div></div>
    <button type="submit">Submit Application</button>
  </form>`
  for (const b of document.querySelectorAll<HTMLButtonElement>('._yesno_1 button')) {
    b.addEventListener('click', () => {
      for (const o of b.parentElement!.querySelectorAll('button')) o.classList.remove('_active_1')
      b.classList.add('_active_1')
    })
  }
  wireComboboxes()
}

export function keka(): void {
  document.body.innerHTML = `
  <form>
    <div class="form-group mb-4"><label>First Name *</label><div class="validation"><input id="firstName" name="firstName" type="text" required></div></div>
    <div class="form-group mb-4"><label>Mobile Phone *</label><div class="row">
      <div class="col-3"><select id="mobilePhone.countryCode" name="mobilePhone.countryCode" class="select2-hidden-accessible" aria-hidden="true">
        ${['+93', '+355', '+213', '+1-684', '+91', '+44', '+65'].map((c) => `<option value="${c}">${c}</option>`).join('')}</select>
        <span class="select2 select2-container"><span role="combobox">+93</span></span></div>
      <div class="col"><input id="mobilePhone.number" name="mobilePhone.number" type="text" required></div></div></div>
    <div class="form-group mb-4"><label>Current Salary</label><div class="row">
      <select id="currentSalary.currency" name="currentSalary.currency">${['AFN', 'ALL', 'INR', 'USD', 'EUR', 'GBP'].map((c) => `<option>${c}</option>`).join('')}</select>
      <input id="currentSalary" name="currentSalary.amount" type="text"></div></div>
    <div class="form-group clear-margin"><label>Course</label><div class="validation"><input id="degree_0" name="EducationDetails[0].degree" type="text"></div></div>
    <div class="form-group"><label class="error-label" style="display:none">Unable to process this file</label><div class="resume-upload-container"><input type="file" id="resume-upload"></div></div>
    <div class="d-flex"><input type="checkbox" id="candidateConsent" name="candidateConsent" value="1"><span>I agree to the processing of my data</span></div>
    <div class="form-floating"><input type="text" id="captcha" name="captcha" required></div>
    <button id="jobApplicationSubmit" type="button">Apply Now</button>
  </form>`
}

/** react-select style: options appear in a listbox as you type; picking one shows it as the single value. */
function wireComboboxes(): void {
  for (const input of document.querySelectorAll<HTMLInputElement>('input[role="combobox"]')) {
    input.addEventListener('input', () => {
      document.querySelector('[data-fake-listbox]')?.remove()
      if (!input.value) return
      const list = document.createElement('div')
      list.setAttribute('role', 'listbox')
      list.setAttribute('data-fake-listbox', '')
      if (input.getAttribute('aria-controls')) list.id = input.getAttribute('aria-controls')!
      for (const o of (input.dataset.options ?? '')
        .split('|')
        .filter((o) => o.toLowerCase().includes(input.value.toLowerCase()))) {
        const opt = document.createElement('div')
        opt.setAttribute('role', 'option')
        opt.textContent = o
        opt.addEventListener('click', () => {
          const shown = document.createElement('div')
          shown.className = 'select__single-value'
          shown.textContent = o
          input.parentElement!.append(shown)
          input.value = ''
          list.remove()
        })
        list.append(opt)
      }
      document.body.append(list)
    })
  }
}

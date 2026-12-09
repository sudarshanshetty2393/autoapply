// Workday marks its controls with data-automation-id attributes that stay the same across companies. Every
// Workday-specific selector lives here, so a change on Workday's side is fixed in one place.

const aid = (id: string) => `[data-automation-id="${id}"]`

export const SEL = {
  page: `${aid('applyFlowPage')}, main, [role="main"]`,
  field: '[data-automation-id^="formField-"]',
  pageHeading: 'h1, h2, h3',
  activeStep: aid('progressBarActiveStep'),
  currentStep: `${aid('progressBar')} [aria-current="step"], [role="progressbar"] [aria-current="step"], li[aria-current="step"]`,

  next: [aid('pageFooterNextButton'), aid('bottom-navigation-next-button'), aid('wd-CommandButton_next')].join(', '),
  autofillWithResume: aid('autofillWithResume'),
  applyManually: aid('applyManually'),
  signIn: [
    aid('signInContent'),
    aid('createAccountContent'),
    aid('signInSubmitButton'),
    aid('createAccountSubmitButton'),
  ].join(', '),
  password: 'input[type="password"]',

  dropdownButton: 'button[aria-haspopup="listbox"]',
  listbox: '[role="listbox"]',
  listOption: '[role="option"]',

  multiselect: [aid('multiselectInputContainer'), 'input[data-uxi-widget-type="selectinput"]'].join(', '),
  multiselectInput: 'input[data-uxi-widget-type="selectinput"], input',
  selectedItem: aid('selectedItem'),
  promptOption: aid('promptOption'),
  promptLeaf: aid('promptLeafNode'),

  dateMonth: aid('dateSectionMonth-input'),
  dateDay: aid('dateSectionDay-input'),
  dateYear: aid('dateSectionYear-input'),
  dateAny: '[data-automation-id^="dateSection"]',

  fileInput: `input[type="file"]${aid('file-upload-input-ref')}, input[type="file"]`,
  fileUploaded: [aid('file-upload-successful'), aid('file-upload-item'), aid('delete-file')].join(', '),

  errorMessage: [aid('errorMessage'), aid('inputAlert')].join(', '),
  required: 'abbr[title="required"], [data-automation-id="requiredMarker"]',
} as const

/** Placeholder texts a dropdown shows before anything is chosen. */
export const EMPTY_CHOICES = /^(select one|select|choose one|choose|none selected|search|)$/i

/** Words on the page once an application has gone through. */
export const SUBMITTED_TEXT =
  /(application (has been |was )?(successfully )?submitted|thank you for (applying|your application|submitting)|we have received your application|you have successfully applied)/i

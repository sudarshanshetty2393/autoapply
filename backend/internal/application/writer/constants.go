package writer

// Where a new resume starts from.
const (
	StartBlank  = "BLANK"  // an example to write over
	StartResume = "RESUME" // one of the user's resumes, as the AI read it
	StartPaste  = "PASTE"  // LaTeX pasted from elsewhere (Overleaf)
)

const (
	contentTypePDF = "application/pdf"

	MsgNotFound      = "this resume doesn't exist any more"
	MsgTooMany       = "you have %d written resumes, the most there can be; delete one first"
	MsgTooLong       = "this resume is too long to keep (over %d KB)"
	MsgTargetTooLong = "the job description is too long (over %d characters)"
	MsgPasteEmpty    = "paste your LaTeX first"
	MsgPasteUnread   = "no resume could be read from this; paste the whole .tex file"
	MsgName          = "give it a name of 1-%d characters"
	MsgOutdated      = "this resume was changed in another tab; reload to get that version"
	MsgEmpty         = "add at least one job, project, school or skill"
	MsgNotPrinted    = "the PDF isn't ready yet; try again in a moment"
	MsgPrintFailed   = "building the PDF failed; try again"
	MsgPreviewFailed = "the page couldn't be drawn"
)

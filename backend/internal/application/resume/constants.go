package resume

const (
	ContentTypePDF = "application/pdf"
	pdfMagic       = "%PDF-"

	LockStateDraft    = "DRAFT"
	LockStateLocked   = "LOCKED"
	LockStateEditable = "EDITABLE"

	VersionDraft = "draft"

	MaxRoleTagLength  = 30
	MaxSkillLength    = 40
	MaxFileNameLength = 100
	BytesPerMB        = 1 << 20

	MsgResumeNotFound    = "resume not found"
	MsgAtsNotReady       = "this resume hasn't been checked yet; try again in a minute"
	MsgBuilderNotReady   = "this resume hasn't been read yet; try again in a few minutes"
	MsgBuilderEmpty      = "add at least one job, project, school or skill"
	MsgAIBusy            = "the AI is busy right now; try again in a minute, or edit by hand"
	MsgRewritesUsed      = "you've used today's %d AI rewrites; edit by hand, or try again tomorrow"
	MsgPreviewFailed     = "the preview couldn't be drawn"
	MsgRenderFailed      = "building the PDF failed; save again to retry"
	MsgDraftNotPrinted   = "the new version's PDF isn't ready yet; confirm it in a moment"
	MsgChangedMeanwhile  = "this resume changed in another tab or window; reload and try again"
	MsgBuilderOutdated   = "a newer version of this resume is in use; reopen the builder to start from it"
	MsgVersionNotFound   = "resume version not found"
	MsgOnlyPDF           = "only PDF files are allowed"
	MsgIdenticalFile     = "this file is identical to the current version"
	MsgNothingToConfirm  = "there is no new file to confirm"
	MsgConfirmFirst      = "confirm the resume first"
	MsgChooseOtherDef    = "make another resume the default first"
	MsgNoDraft           = "this resume has no draft version"
	MsgFileRequired      = "file is required"
	MsgNoTextFound       = "no text found in the PDF; is it a scanned image? upload a text PDF"
	MsgExtractionFailure = "text extraction failed: "
)

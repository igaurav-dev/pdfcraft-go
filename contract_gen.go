// GENERATED FILE — do not edit.
// Written by packages/contract/scripts/sync-polyglot.mjs from the same
// definitions the PDFCraft API validates requests against.
// Editing it by hand will be silently overwritten on the next sync.

package pdfcraft

// ContractHash fingerprints the API contract these constants came from.
const ContractHash = "55f7496b4df1c854e267c4df67f051ace3032ffcfc34243a265e2222e1f246a9"

// ErrorCodes are the stable machine-readable codes. Switch on these, never on
// the message, which is written for humans and may be reworded.
var ErrorCodes = []string{
	"invalid_request",
	"invalid_api_key",
	"payment_required",
	"not_found",
	"render_timeout",
	"render_failed",
	"rate_limited",
	"quota_exceeded",
	"demo_busy",
	"unsupported_file",
	"extraction_failed",
	"internal_error",
}

var PageFormats = []string{
	"A4",
	"A3",
	"A5",
	"Letter",
	"Legal",
	"Tabloid",
}

var EmulateMedia = []string{
	"print",
	"screen",
}

var OutputModes = []string{
	"binary",
	"url",
}

var ExtractOutputModes = []string{
	"inline",
	"url",
}

const (
	MaxTimeoutMS     = 120000
	DefaultTimeoutMS = 30000
)

// A11ySeverities are ordered worst first, which callers rely on for ranking.
var A11ySeverities = []string{
	"blocker",
	"major",
	"minor",
	"pass",
}

// ScanStatuses is the scan lifecycle. Poll until the status is terminal.
var ScanStatuses = []string{
	"queued",
	"crawling",
	"checking",
	"succeeded",
	"failed",
}

// FindingLayers says which half found it. "geometric" is the half a
// conformance validator cannot do.
var FindingLayers = []string{
	"machine",
	"geometric",
}

// PDFOutputModes is what a /v1/pdf/* call returns. The client sets it per method.
var PDFOutputModes = []string{
	"binary",
	"url",
	"base64",
}

var CompressLevels = []string{
	"light",
	"balanced",
	"strong",
}

var PagePositions = []string{
	"top-left",
	"top-center",
	"top-right",
	"bottom-left",
	"bottom-center",
	"bottom-right",
}

var ImagePageSizes = []string{
	"fit",
	"a4",
	"letter",
}

// PipelineSteps are the step names a pipeline accepts.
var PipelineSteps = []string{
	"merge",
	"images_to_pdf",
	"compress",
	"page_numbers",
	"watermark",
	"rotate",
	"metadata",
	"split",
}

const MaxPipelineSteps = 10

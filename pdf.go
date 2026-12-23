package pdfcraft

// Page operations: client.PDF.Merge(...), client.PDF.Compress(...) and the
// rest, plus client.Pipeline.Run(...). Each is one of the free tools on
// pdfcraft.dev, run on the server by the same code. Pages are counted from 1
// and a range looks like "1-3, 5".

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
)

// File is a file going to the API: its bytes, or an https URL the API fetches
// (see URL). A []byte is assignable to it, so File: data works directly.
type File []byte

// URL makes a File the API fetches itself, instead of bytes you send.
func URL(raw string) File { return File(raw) }

// MarshalJSON sends bytes as base64 and a URL as itself.
func (f File) MarshalJSON() ([]byte, error) {
	if bytes.HasPrefix(f, []byte("https://")) || bytes.HasPrefix(f, []byte("http://")) {
		return json.Marshal(string(f))
	}
	return json.Marshal(base64.StdEncoding.EncodeToString(f))
}

// OutputFile is one file of a split, a page-to-picture conversion or a pipeline.
type OutputFile struct {
	Name        string
	ContentType string
	Data        []byte
}

// PageEntry is one page of the rebuilt document in PDF.Pages.
type PageEntry struct {
	Page   int `json:"page"`
	Rotate int `json:"rotate,omitempty"`
}

// MetadataFields are the document information fields. An empty string clears one.
type MetadataFields struct {
	Title    *string `json:"title,omitempty"`
	Author   *string `json:"author,omitempty"`
	Subject  *string `json:"subject,omitempty"`
	Keywords *string `json:"keywords,omitempty"`
	Creator  *string `json:"creator,omitempty"`
	Producer *string `json:"producer,omitempty"`
}

type MergeRequest struct {
	Files     []File `json:"files"`
	Bookmarks bool   `json:"bookmarks,omitempty"`
}

// SplitRequest: Mode "ranges" with Ranges like "1-3, 4", or "every" with Size.
type SplitRequest struct {
	File   File   `json:"file"`
	Mode   string `json:"mode"`
	Ranges string `json:"ranges,omitempty"`
	Size   int    `json:"size,omitempty"`
}

type PagesRequest struct {
	File  File        `json:"file"`
	Order []PageEntry `json:"order"`
}

type RotateRequest struct {
	File    File   `json:"file"`
	Degrees int    `json:"degrees"`
	Pages   string `json:"pages,omitempty"`
}

type DeletePagesRequest struct {
	File  File   `json:"file"`
	Pages string `json:"pages"`
}

type ExtractPagesRequest struct {
	File  File   `json:"file"`
	Pages string `json:"pages"`
}

// CompressRequest: Level is one of CompressLevels; default "balanced".
type CompressRequest struct {
	File  File   `json:"file"`
	Level string `json:"level,omitempty"`
}

// StampImageRequest places a picture. X, Y and Width are 0 to 1 of the page.
type StampImageRequest struct {
	File    File    `json:"file"`
	Image   File    `json:"image"`
	Page    int     `json:"page,omitempty"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Width   float64 `json:"width"`
	Caption string  `json:"caption,omitempty"`
}

// FillFormRequest: values are strings, or booleans for checkboxes.
type FillFormRequest struct {
	File    File           `json:"file"`
	Values  map[string]any `json:"values"`
	Flatten bool           `json:"flatten,omitempty"`
}

type FormFieldsRequest struct {
	File File `json:"file"`
}

// PageNumbersRequest: Format takes {n} and {total}; Position is one of PagePositions.
type PageNumbersRequest struct {
	File      File     `json:"file"`
	Position  string   `json:"position,omitempty"`
	Format    string   `json:"format,omitempty"`
	Start     *int     `json:"start,omitempty"`
	SkipFirst bool     `json:"skip_first,omitempty"`
	Size      *float64 `json:"size,omitempty"`
	Margin    *float64 `json:"margin,omitempty"`
}

type WatermarkRequest struct {
	File    File     `json:"file"`
	Text    string   `json:"text"`
	Size    *float64 `json:"size,omitempty"`
	Opacity *float64 `json:"opacity,omitempty"`
	Angle   *float64 `json:"angle,omitempty"`
	Color   string   `json:"color,omitempty"`
	Tile    bool     `json:"tile,omitempty"`
	Pages   string   `json:"pages,omitempty"`
}

// FromImagesRequest: PNG and JPEG go in untouched; WebP, GIF, TIFF and AVIF are converted.
type FromImagesRequest struct {
	Images      []File   `json:"images"`
	PageSize    string   `json:"page_size,omitempty"`
	Orientation string   `json:"orientation,omitempty"`
	Margin      *float64 `json:"margin,omitempty"`
}

// ToImagesRequest: Format "jpg" (default) or "png"; DPI 36 to 300, default 150.
type ToImagesRequest struct {
	File   File   `json:"file"`
	Format string `json:"format,omitempty"`
	DPI    int    `json:"dpi,omitempty"`
	Pages  string `json:"pages,omitempty"`
}

type ToMarkdownRequest struct {
	File  File   `json:"file"`
	Pages string `json:"pages,omitempty"`
}

type ToTextRequest struct {
	File  File   `json:"file"`
	Pages string `json:"pages,omitempty"`
}

// MetadataRequest reads the fields when Set is nil and Clear is false.
type MetadataRequest struct {
	File  File            `json:"file"`
	Set   *MetadataFields `json:"set,omitempty"`
	Clear bool            `json:"clear,omitempty"`
}

// PipelineStep is exactly one step: set one field, named for the tool.
type PipelineStep map[string]any

type PipelineRequest struct {
	Files []File         `json:"files"`
	Steps []PipelineStep `json:"steps"`
}

// PDFUsage is what a call was billed: one unit per page processed.
type PDFUsage struct {
	Pages int `json:"pages"`
}

type FormField struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Value     string   `json:"value"`
	Options   []string `json:"options,omitempty"`
	Multiline bool     `json:"multiline,omitempty"`
	ReadOnly  bool     `json:"readOnly"`
}

type FormFieldsResponse struct {
	ID     string      `json:"id"`
	Fields []FormField `json:"fields"`
	Usage  PDFUsage    `json:"usage"`
}

type TextResponse struct {
	ID               string   `json:"id"`
	Markdown         string   `json:"markdown,omitempty"`
	Text             string   `json:"text,omitempty"`
	PageCount        int      `json:"page_count"`
	PagesWithoutText []int    `json:"pages_without_text,omitempty"`
	Usage            PDFUsage `json:"usage"`
}

type MetadataResponse struct {
	ID       string `json:"id"`
	Metadata struct {
		Title    string `json:"title"`
		Author   string `json:"author"`
		Subject  string `json:"subject"`
		Keywords string `json:"keywords"`
		Creator  string `json:"creator"`
		Producer string `json:"producer"`
		Pages    int    `json:"pages"`
		Created  string `json:"created,omitempty"`
		Modified string `json:"modified,omitempty"`
	} `json:"metadata"`
	Usage PDFUsage `json:"usage"`
}

// PDFService holds the page operations. Reach it as client.PDF.
type PDFService struct{ c *Client }

// PipelineService runs several page operations in one call. Reach it as client.Pipeline.
type PipelineService struct{ c *Client }

func (s *PDFService) Merge(ctx context.Context, req MergeRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/merge", req, key(idempotencyKey))
}

func (s *PDFService) Split(ctx context.Context, req SplitRequest, idempotencyKey ...string) ([]OutputFile, error) {
	return s.c.pdfFiles(ctx, "/v1/pdf/split", req, key(idempotencyKey))
}

func (s *PDFService) Pages(ctx context.Context, req PagesRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/pages", req, key(idempotencyKey))
}

func (s *PDFService) Rotate(ctx context.Context, req RotateRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/rotate", req, key(idempotencyKey))
}

func (s *PDFService) DeletePages(ctx context.Context, req DeletePagesRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/delete-pages", req, key(idempotencyKey))
}

func (s *PDFService) ExtractPages(ctx context.Context, req ExtractPagesRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/extract-pages", req, key(idempotencyKey))
}

func (s *PDFService) Compress(ctx context.Context, req CompressRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/compress", req, key(idempotencyKey))
}

func (s *PDFService) StampImage(ctx context.Context, req StampImageRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/stamp-image", req, key(idempotencyKey))
}

func (s *PDFService) FillForm(ctx context.Context, req FillFormRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/fill-form", req, key(idempotencyKey))
}

func (s *PDFService) FormFields(ctx context.Context, req FormFieldsRequest) (*FormFieldsResponse, error) {
	return decode[FormFieldsResponse](s.c.do(ctx, http.MethodPost, "/v1/pdf/form-fields", req, ""))
}

func (s *PDFService) PageNumbers(ctx context.Context, req PageNumbersRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/page-numbers", req, key(idempotencyKey))
}

func (s *PDFService) Watermark(ctx context.Context, req WatermarkRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/watermark", req, key(idempotencyKey))
}

func (s *PDFService) FromImages(ctx context.Context, req FromImagesRequest, idempotencyKey ...string) ([]byte, error) {
	return s.c.pdfFile(ctx, "/v1/pdf/from-images", req, key(idempotencyKey))
}

func (s *PDFService) ToImages(ctx context.Context, req ToImagesRequest, idempotencyKey ...string) ([]OutputFile, error) {
	return s.c.pdfFiles(ctx, "/v1/pdf/to-images", req, key(idempotencyKey))
}

func (s *PDFService) ToMarkdown(ctx context.Context, req ToMarkdownRequest) (*TextResponse, error) {
	return decode[TextResponse](s.c.do(ctx, http.MethodPost, "/v1/pdf/to-markdown", req, ""))
}

func (s *PDFService) ToText(ctx context.Context, req ToTextRequest) (*TextResponse, error) {
	return decode[TextResponse](s.c.do(ctx, http.MethodPost, "/v1/pdf/to-text", req, ""))
}

// Metadata reads the document information. To rewrite it, use SetMetadata.
func (s *PDFService) Metadata(ctx context.Context, req MetadataRequest) (*MetadataResponse, error) {
	if req.Set != nil || req.Clear {
		return nil, newError("invalid_request", "Metadata only reads; call SetMetadata to change fields.", 400, "")
	}
	return decode[MetadataResponse](s.c.do(ctx, http.MethodPost, "/v1/pdf/metadata", req, ""))
}

// SetMetadata rewrites the document information and returns the new PDF.
// Clear also drops the XMP copy most tools leave behind.
func (s *PDFService) SetMetadata(ctx context.Context, req MetadataRequest, idempotencyKey ...string) ([]byte, error) {
	if req.Set == nil && !req.Clear {
		return nil, newError("invalid_request", "SetMetadata needs Set or Clear.", 400, "")
	}
	return s.c.pdfFile(ctx, "/v1/pdf/metadata", req, key(idempotencyKey))
}

// Run runs up to ten steps in one call. Several files are joined first by
// "merge" or "images_to_pdf", and "split" can only come last.
func (s *PipelineService) Run(ctx context.Context, req PipelineRequest, idempotencyKey ...string) ([]OutputFile, error) {
	return s.c.pdfFiles(ctx, "/v1/pipeline", req, key(idempotencyKey))
}

func (c *Client) pdfFile(ctx context.Context, path string, req any, idempotencyKey string) ([]byte, error) {
	body, err := withOutput(req, "binary")
	if err != nil {
		return nil, err
	}
	response, err := c.do(ctx, http.MethodPost, path, body, idempotencyKey)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return io.ReadAll(response.Body)
}

func (c *Client) pdfFiles(ctx context.Context, path string, req any, idempotencyKey string) ([]OutputFile, error) {
	body, err := withOutput(req, "base64")
	if err != nil {
		return nil, err
	}
	type wire struct {
		Files []struct {
			Name        string `json:"name"`
			ContentType string `json:"content_type"`
			Data        []byte `json:"data"`
		} `json:"files"`
	}
	decoded, err := decode[wire](c.do(ctx, http.MethodPost, path, body, idempotencyKey))
	if err != nil {
		return nil, err
	}
	out := make([]OutputFile, 0, len(decoded.Files))
	for _, f := range decoded.Files {
		out = append(out, OutputFile{Name: f.Name, ContentType: f.ContentType, Data: f.Data})
	}
	return out, nil
}

// String, Int and Float return a pointer to their argument, for the optional
// fields that must tell "not set" from zero: an Angle of 0 is a real choice.
func String(v string) *string { return &v }

// Int returns a pointer to v. See String.
func Int(v int) *int { return &v }

// Float returns a pointer to v. See String.
func Float(v float64) *float64 { return &v }

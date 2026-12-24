package pdfcraft

import (
	"context"
	"testing"
)

func TestPDFMergeSendsBase64AndURLs(t *testing.T) {
	server, seen := serve(t)
	out, err := mustClient(t, server.URL).PDF.Merge(context.Background(), MergeRequest{
		Files:     []File{[]byte("%PDF-a"), URL("https://x.test/a.pdf")},
		Bookmarks: true,
	})
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if string(out[:4]) != "%PDF" {
		t.Errorf("body = %q", out)
	}
	got := (*seen)[0]
	if got.path != "/v1/pdf/merge" {
		t.Errorf("path = %s", got.path)
	}
	files := got.body["files"].([]any)
	if files[0] != "JVBERi1h" || files[1] != "https://x.test/a.pdf" {
		t.Errorf("files = %v", files)
	}
	if got.body["output"] != "binary" || got.body["bookmarks"] != true {
		t.Errorf("body = %v", got.body)
	}
}

func TestPDFSplitDecodesFiles(t *testing.T) {
	server, seen := serve(t, step{status: 200, body: `{"id":"pdf_1","files":[{"name":"p1.pdf","content_type":"application/pdf","data":"JVBERi0x"}],"usage":{"pages":1}}`})
	files, err := mustClient(t, server.URL).PDF.Split(context.Background(), SplitRequest{File: []byte("%PDF"), Mode: "every", Size: 1})
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	if len(files) != 1 || files[0].Name != "p1.pdf" || string(files[0].Data) != "%PDF-1" {
		t.Errorf("files = %+v", files)
	}
	if (*seen)[0].body["output"] != "base64" {
		t.Errorf("output = %v", (*seen)[0].body["output"])
	}
}

func TestPipelineRunPostsSteps(t *testing.T) {
	server, seen := serve(t, step{status: 200, body: `{"id":"pdf_1","files":[],"usage":{"pages":0}}`})
	_, err := mustClient(t, server.URL).Pipeline.Run(context.Background(), PipelineRequest{
		Files: []File{[]byte("%PDF")},
		Steps: []PipelineStep{{"merge": map[string]any{}}, {"compress": map[string]any{"level": "strong"}}},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if (*seen)[0].path != "/v1/pipeline" || len((*seen)[0].body["steps"].([]any)) != 2 {
		t.Errorf("seen = %+v", (*seen)[0])
	}
}

func TestMetadataReadRefusesSet(t *testing.T) {
	server, seen := serve(t)
	title := "x"
	_, err := mustClient(t, server.URL).PDF.Metadata(context.Background(), MetadataRequest{File: []byte("%PDF"), Set: &MetadataFields{Title: &title}})
	if err == nil || len(*seen) != 0 {
		t.Fatalf("expected a local refusal, got %v with %d requests", err, len(*seen))
	}
}

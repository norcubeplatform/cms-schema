package content

import (
	"slices"
	"testing"
)

func TestMediaSidecarPaths(t *testing.T) {
	if got := MediaSidecarPath("/public/uploads/team/photo.jpg"); got != ".norcube/cms/meta/public/uploads/team/photo.jpg.yml" {
		t.Fatalf("path: %s", got)
	}
	if MediaSidecarPath("  ") != "" {
		t.Fatal("empty")
	}
	if got, ok := MediaPathForSidecar(".norcube/cms/meta/public/uploads/photo.jpg.yml"); !ok || got != "public/uploads/photo.jpg" {
		t.Fatalf("media: %s %v", got, ok)
	}
	for _, p := range []string{".norcube/cms/meta/src/content/pages/about.yml", "public/photo.jpg.yml", ".norcube/cms/meta/photo.jpg"} {
		if got, ok := MediaPathForSidecar(p); ok {
			t.Errorf("%s: %s", p, got)
		}
	}
	// A page's sidecar still finds its page, and a media sidecar its file.
	if got := ContentPathsForSidecar(".norcube/cms/meta/src/content/pages/about.yml"); !slices.Contains(got, "src/content/pages/about.md") || slices.Contains(got, "src/content/pages/about") {
		t.Errorf("page: %v", got)
	}
	if got := ContentPathsForSidecar(".norcube/cms/meta/public/uploads/photo.jpg.yml"); !slices.Contains(got, "public/uploads/photo.jpg") {
		t.Errorf("media: %v", got)
	}
}

func TestMediaSidecarRoundTrip(t *testing.T) {
	in := Sidecar{Media: &MediaSource{
		Source: MediaSourceStock, Provider: "pexels", ID: "3184465",
		SourceURL: "https://www.pexels.com/photo/3184465/", Author: "Fauxels", AuthorURL: "https://www.pexels.com/@fauxels",
		License: "pexels", LicenseURL: "https://www.pexels.com/license/", ImportedAt: "2026-12-03T10:15:00Z",
		ImportedBy: "0b6c1f7e-4a3e-4b8e-9f0e-1c2d3e4f5a6b", Original: &MediaSize{Width: 6000, Height: 4000},
	}}
	raw, err := MarshalSidecar(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseSidecar(raw)
	if err != nil {
		t.Fatal(err)
	}
	if out.SchemaVersion != 1 || out.Page != "" || out.Media == nil || *out.Media.Original != *in.Media.Original || out.Media.ID != "3184465" || out.Media.Author != "Fauxels" {
		t.Fatalf("round trip: %+v %+v", out, out.Media)
	}
}

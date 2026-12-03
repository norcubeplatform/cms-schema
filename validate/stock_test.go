package validate_test

import (
	"testing"

	"github.com/norcubeplatform/cms-schema/report"
	"github.com/norcubeplatform/cms-schema/validate"
)

// A stock photo's sidecar keeps the file's extension and belongs to the
// file: it is an orphan only once the file is gone.
func TestMediaSidecarIsOrphanOnlyWithoutItsFile(t *testing.T) {
	files := base()
	files["public/uploads/team-pexels-1.jpg"] = "jpeg"
	files[".norcube/cms/meta/public/uploads/team-pexels-1.jpg.yml"] = "schemaVersion: 1\nmedia:\n  source: stock\n  provider: pexels\n  id: \"1\"\n  license: pexels\n"
	files[".norcube/cms/meta/public/uploads/gone-pexels-2.jpg.yml"] = "schemaVersion: 1\nmedia:\n  source: stock\n  provider: pexels\n  id: \"2\"\n  license: pexels\n"
	res, err := validate.Site(site(files), validate.Options{Only: []string{validate.ScopeLinks}})
	if err != nil {
		t.Fatal(err)
	}
	got := rules(res.Findings)
	if got[".norcube/cms/meta/public/uploads/team-pexels-1.jpg.yml# "+string(report.RuleLinksOrphanSidecar)] != 0 {
		t.Errorf("a sidecar with its file is an orphan: %v", got)
	}
	if got[".norcube/cms/meta/public/uploads/gone-pexels-2.jpg.yml# "+string(report.RuleLinksOrphanSidecar)] != 1 {
		t.Errorf("a sidecar without its file is not reported: %v", got)
	}
}

// A schema that offers stock photos and says where their credit goes is
// clean.
func TestStockSchemaIsClean(t *testing.T) {
	files := base()
	files[".norcube/cms/config.yml"] = "pagesDir: src/content/pages\npreview: {defaultLocale: en, locales: [en]}\nstock:\n  providers: [pexels, pixabay]\n  licenses: [pexels, pixabay, cc0]\n"
	files[".norcube/cms/collections/posts.yml"] = `label: Posts
path: src/content/posts
fields:
  - key: title
    type: text
    label: Title
    required: true
  - key: hero
    type: image
    label: Hero
    credit: hero_credit
  - key: hero_credit
    type: text
    label: Photo credit
  - key: card
    type: group
    label: Card
    fields:
      - key: photo
        type: image
        label: Photo
        stock: true
      - key: by
        type: richtext
        label: Credit
        role: credit
  - key: icon
    type: image
    label: Icon
    stock: false
`
	res, err := validate.Site(site(files), validate.Options{Only: []string{validate.ScopeSchema}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range res.Findings {
		if f.Rule == report.RuleSchemaInvalidStock || f.Rule == report.RuleSchemaUnknownKnob || f.Rule == report.RuleSchemaUnknownRole {
			t.Errorf("%s#%s %s %s: %s", f.File, f.Path, f.Rule, f.Cause, f.Message)
		}
	}
}

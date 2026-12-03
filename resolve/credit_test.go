package resolve_test

import (
	"testing"

	"github.com/norcubeplatform/cms-schema/resolve"
	"github.com/norcubeplatform/cms-schema/schema"
)

func TestCreditOf(t *testing.T) {
	f := func(m map[string]any) schema.Field { return schema.ParseField(m) }
	image := f(map[string]any{"key": "image", "type": "image", "credit": "by"})
	by := f(map[string]any{"key": "by", "type": "text"})
	role := f(map[string]any{"key": "line", "type": "paragraph", "role": "credit"})
	cases := []struct {
		name     string
		siblings []schema.Field
		image    schema.Field
		want     string
	}{
		{"named", []schema.Field{image, by}, image, "by"},
		{"named over the role", []schema.Field{image, by, role}, image, "by"},
		{"named field missing", []schema.Field{image}, image, ""},
		{"named field not text", []schema.Field{image, f(map[string]any{"key": "by", "type": "number"})}, image, ""},
		{"named itself", []schema.Field{f(map[string]any{"key": "image", "type": "image", "credit": "image"})}, f(map[string]any{"key": "image", "type": "image", "credit": "image"}), ""},
		{"role beside one image", []schema.Field{f(map[string]any{"key": "image", "type": "image"}), role}, f(map[string]any{"key": "image", "type": "image"}), "line"},
		{"role beside two images", []schema.Field{f(map[string]any{"key": "a", "type": "image"}), f(map[string]any{"key": "b", "type": "image"}), role}, f(map[string]any{"key": "a", "type": "image"}), ""},
		{"role twice", []schema.Field{f(map[string]any{"key": "image", "type": "image"}), role, f(map[string]any{"key": "other", "type": "text", "role": "credit"})}, f(map[string]any{"key": "image", "type": "image"}), ""},
		{"a localized group", []schema.Field{f(map[string]any{"key": "image", "type": "image", "credit": "loc"}), f(map[string]any{"key": "loc", "type": "group", "localized": true, "fields": []any{map[string]any{"key": "en", "type": "text"}}})}, f(map[string]any{"key": "image", "type": "image", "credit": "loc"}), ""},
		{"none", []schema.Field{f(map[string]any{"key": "image", "type": "image"}), by}, f(map[string]any{"key": "image", "type": "image"}), ""},
	}
	for _, c := range cases {
		got, ok := resolve.CreditOf(c.siblings, c.image)
		if c.want == "" {
			if ok {
				t.Errorf("%s: got %q", c.name, got.Key)
			}
			continue
		}
		if !ok || got.Key != c.want {
			t.Errorf("%s: got %q %v, want %q", c.name, got.Key, ok, c.want)
		}
	}
}

func TestCollectionRolesSayCreditAndStock(t *testing.T) {
	cfg := loadSchema(t, map[string]string{
		".norcube/cms/config.yml": "pagesDir: src/content/pages\nstock:\n  providers: [pexels]\n",
		".norcube/cms/collections/pages.yml": `label: Pages
path: src/content/pages
fields:
  - key: hero
    type: group
    label: Hero
    fields:
      - key: image
        type: image
        label: Image
      - key: credit
        type: richtext
        label: Credit
        format: html
        role: credit
  - key: icon
    type: image
    label: Icon
    stock: false
`,
	})
	roles := resolve.CollectionRoles(cfg, cfg.Collections["pages"])
	if len(roles.Images) != 2 {
		t.Fatalf("images: %+v", roles.Images)
	}
	hero, icon := roles.Images[0], roles.Images[1]
	if hero.Image != "hero.image" || hero.Credit != "hero.credit" || hero.CreditFormat != schema.CreditFormatHTML || hero.NoStock {
		t.Errorf("hero: %+v", hero)
	}
	if icon.Image != "icon" || icon.Credit != "" || !icon.NoStock {
		t.Errorf("icon: %+v", icon)
	}
}

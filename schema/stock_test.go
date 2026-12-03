package schema

import (
	"slices"
	"testing"
)

// The ids are frozen once released: a schema that names one keeps
// working, and the CMS registers an adapter per id.
func TestStockIDsAreFrozen(t *testing.T) {
	providers := []StockProvider{"pexels", "pixabay", "unsplash", "openverse", "wikimedia"}
	if got := StockProviders(); !slices.Equal(got, providers) {
		t.Fatalf("providers: %v", got)
	}
	licenses := []StockLicense{"pexels", "pixabay", "unsplash", "cc0", "pdm"}
	if got := StockLicenses(); !slices.Equal(got, licenses) {
		t.Fatalf("licences: %v", got)
	}
	if KnownStockProvider("flickr") || !KnownStockProvider(StockProviderPexels) || KnownStockLicense("cc-by") || !KnownStockLicense(StockLicensePDM) {
		t.Fatal("known ids")
	}
}

func TestStockBlockKeepsKnownIDsOnce(t *testing.T) {
	cfg, err := Parse(map[string]any{"stock": map[string]any{
		"providers": []any{"pixabay", " pexels ", "pixabay", "flickr", 7},
		"licenses":  []any{"cc0", "cc-by", "cc0"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.Stock.Providers, []StockProvider{StockProviderPixabay, StockProviderPexels}) {
		t.Fatalf("providers: %v", cfg.Stock.Providers)
	}
	if !slices.Equal(cfg.Stock.Licenses, []StockLicense{StockLicenseCC0}) {
		t.Fatalf("licences: %v", cfg.Stock.Licenses)
	}
	if !cfg.Stock.Allows(StockProviderPexels) || cfg.Stock.Allows(StockProviderUnsplash) {
		t.Fatal("allows")
	}
	if !cfg.Stock.AllowsLicense(StockLicenseCC0) || cfg.Stock.AllowsLicense(StockLicensePexels) {
		t.Fatal("licence filter")
	}
	if !(Stock{}).AllowsLicense(StockLicensePexels) {
		t.Fatal("no filter allows every licence")
	}
	for _, v := range []any{nil, "pexels", []any{"pexels"}} {
		c, _ := Parse(map[string]any{"stock": v})
		if len(c.Stock.Providers) != 0 {
			t.Fatalf("%v: %v", v, c.Stock.Providers)
		}
	}
}

func TestStockProvidersForAField(t *testing.T) {
	cfg, _ := Parse(map[string]any{"stock": map[string]any{"providers": []any{"pexels"}}})
	on := ParseField(map[string]any{"key": "hero", "type": "image"})
	off := ParseField(map[string]any{"key": "icon", "type": "image", "stock": false})
	said := ParseField(map[string]any{"key": "team", "type": "image", "stock": true, "credit": " team_credit "})
	text := ParseField(map[string]any{"key": "title", "type": "text", "stock": true})
	if got := cfg.StockProvidersFor(on); !slices.Equal(got, []StockProvider{StockProviderPexels}) {
		t.Fatalf("default: %v", got)
	}
	if got := cfg.StockProvidersFor(said); len(got) != 1 || said.Credit != "team_credit" || said.Stock == nil || !*said.Stock {
		t.Fatalf("stock: true: %v %q", got, said.Credit)
	}
	if got := cfg.StockProvidersFor(off); got != nil || !off.StockOff() {
		t.Fatalf("stock: false: %v", got)
	}
	if got := cfg.StockProvidersFor(text); got != nil || text.Extra["stock"] != true {
		t.Fatalf("a text field: %v, extra %v", got, text.Extra)
	}
	none, _ := Parse(map[string]any{})
	if got := none.StockProvidersFor(on); len(got) != 0 {
		t.Fatalf("a site without stock: %v", got)
	}
}

func TestCreditFormats(t *testing.T) {
	cases := map[string]map[string]any{
		CreditFormatText:     {"type": "text"},
		CreditFormatMarkdown: {"type": "richtext"},
		CreditFormatHTML:     {"type": "richtext", "format": "html"},
	}
	for want, m := range cases {
		if got := ParseField(m).CreditFormat(); got != want {
			t.Errorf("%v: %s, want %s", m, got, want)
		}
	}
	if got := ParseField(map[string]any{"type": "paragraph"}).CreditFormat(); got != CreditFormatText {
		t.Errorf("paragraph: %s", got)
	}
	if !HoldsCredit(TypeMarkdown) || HoldsCredit(TypeNumber) || HoldsCredit(TypeImage) {
		t.Error("holds credit")
	}
	if !KnownRole(RoleCredit) || !RoleAccepts(RoleCredit, TypeRichText) || RoleAccepts(RoleCredit, TypeLink) {
		t.Error("credit role")
	}
}

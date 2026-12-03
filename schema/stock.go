package schema

import (
	"slices"
	"strings"
)

// Stock photos: an editor filling an image field can pick a free stock
// photo instead of uploading one. The site's config.yml says which
// providers its editors may use (`stock: {providers: [...]}`), an image
// field can opt out (`stock: false`), and an image can say where the
// photo's credit goes (`credit: <sibling key>`, or a sibling with
// `role: credit`). What a provider is and does (its API, its licence
// terms) is the Norcube CMS's; this module declares only the ids a schema
// may name, so `nrc cms validate` checks a schema offline and the CMS
// reads the same list.

// StockProvider is a stock photo library a site may allow. The values are
// frozen once released.
type StockProvider string

const (
	StockProviderPexels    StockProvider = "pexels"
	StockProviderPixabay   StockProvider = "pixabay"
	StockProviderUnsplash  StockProvider = "unsplash"
	StockProviderOpenverse StockProvider = "openverse"
	StockProviderWikimedia StockProvider = "wikimedia"
)

var stockProviders = []StockProvider{
	StockProviderPexels, StockProviderPixabay, StockProviderUnsplash, StockProviderOpenverse, StockProviderWikimedia,
}

// StockProviders lists every provider id a schema may name, in a stable
// order.
func StockProviders() []StockProvider { return append([]StockProvider(nil), stockProviders...) }

// KnownStockProvider reports whether p is a provider id this module
// declares.
func KnownStockProvider(p StockProvider) bool { return slices.Contains(stockProviders, p) }

// StockLicense is the licence a stock photo is under: a provider's own
// licence, or a public domain dedication of a work from a library of
// mixed licences. The values are frozen once released.
type StockLicense string

const (
	StockLicensePexels   StockLicense = "pexels"
	StockLicensePixabay  StockLicense = "pixabay"
	StockLicenseUnsplash StockLicense = "unsplash"
	// StockLicenseCC0 is Creative Commons Zero.
	StockLicenseCC0 StockLicense = "cc0"
	// StockLicensePDM is the Public Domain Mark.
	StockLicensePDM StockLicense = "pdm"
)

var stockLicenses = []StockLicense{
	StockLicensePexels, StockLicensePixabay, StockLicenseUnsplash, StockLicenseCC0, StockLicensePDM,
}

// StockLicenses lists every licence id, in a stable order.
func StockLicenses() []StockLicense { return append([]StockLicense(nil), stockLicenses...) }

// KnownStockLicense reports whether l is a licence id this module
// declares.
func KnownStockLicense(l StockLicense) bool { return slices.Contains(stockLicenses, l) }

// Keys of the site's `stock` block and the image field knobs.
const (
	// StockKey is the site's block in config.yml.
	StockKey = "stock"
	// StockKeyProviders lists the providers editors may use, in the
	// order the picker shows them.
	StockKeyProviders = "providers"
	// StockKeyLicenses, when set, narrows the photos to these licences
	// (for libraries of mixed licences).
	StockKeyLicenses = "licenses"
	// KnobStock on an image field: false says the field never offers
	// stock photos.
	KnobStock = "stock"
	// KnobCredit on an image field names the sibling field the photo's
	// credit is written into.
	KnobCredit = "credit"
)

// MaxStockEntries bounds each list of the stock block.
const MaxStockEntries = 20

// Stock is the site's `stock` block. Entries that are not known ids are
// dropped here; the validator reports them (schema.invalid_stock).
type Stock struct {
	// Providers are the providers editors may use, in order, each once.
	// Empty means no image field offers stock photos.
	Providers []StockProvider
	// Licenses, when not empty, are the only licences a photo may have.
	Licenses []StockLicense
}

// Allows reports whether the site allows provider p.
func (s Stock) Allows(p StockProvider) bool { return slices.Contains(s.Providers, p) }

// AllowsLicense reports whether a photo under licence l may be used: any
// licence when the site names none, else one it names.
func (s Stock) AllowsLicense(l StockLicense) bool {
	return len(s.Licenses) == 0 || slices.Contains(s.Licenses, l)
}

// parseStock reads the site's `stock` block: known ids only, each once,
// at most MaxStockEntries each.
func parseStock(v any) Stock {
	m, ok := v.(map[string]any)
	if !ok {
		return Stock{}
	}
	var out Stock
	for _, raw := range trimmedStrings(m[StockKeyProviders]) {
		p := StockProvider(raw)
		if KnownStockProvider(p) && !slices.Contains(out.Providers, p) && len(out.Providers) < MaxStockEntries {
			out.Providers = append(out.Providers, p)
		}
	}
	for _, raw := range trimmedStrings(m[StockKeyLicenses]) {
		l := StockLicense(raw)
		if KnownStockLicense(l) && !slices.Contains(out.Licenses, l) && len(out.Licenses) < MaxStockEntries {
			out.Licenses = append(out.Licenses, l)
		}
	}
	return out
}

// StockProvidersFor lists the providers an image field offers: the site's,
// unless the field says `stock: false`. A field that is not an image
// offers none.
func (c *Config) StockProvidersFor(f Field) []StockProvider {
	if c == nil || Canonical(f.Type) != TypeImage || f.StockOff() {
		return nil
	}
	return append([]StockProvider(nil), c.Stock.Providers...)
}

// StockOff reports whether the field says `stock: false`.
func (f Field) StockOff() bool { return f.Stock != nil && !*f.Stock }

// creditTypes are the canonical types that can hold a photo credit: a
// line of text, or text with links.
var creditTypes = []string{TypeText, TypeParagraph, TypeRichText}

// CreditTypes lists the canonical field types that can hold a credit.
func CreditTypes() []string { return append([]string(nil), creditTypes...) }

// HoldsCredit reports whether a field of type t can hold a photo credit.
func HoldsCredit(t string) bool { return slices.Contains(creditTypes, Canonical(t)) }

// creditOf reads an image's `credit` knob: the sibling's key, trimmed;
// empty when absent or not text.
func creditOf(m map[string]any) string {
	s, _ := m[KnobCredit].(string)
	return strings.TrimSpace(s)
}

// CreditFormat is how a credit is written into a field of this type:
// CreditFormatText for text and paragraph fields, CreditFormatMarkdown or
// CreditFormatHTML for a rich text field by its `format`.
func (f Field) CreditFormat() string {
	if Canonical(f.Type) != TypeRichText {
		return CreditFormatText
	}
	if f.Type == TypeHTML || strings.EqualFold(f.Format, RichTextFormatHTML) {
		return CreditFormatHTML
	}
	return CreditFormatMarkdown
}

// The forms a credit is written in.
const (
	CreditFormatText     = "text"
	CreditFormatMarkdown = "markdown"
	CreditFormatHTML     = "html"
)

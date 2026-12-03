package schema

import "slices"

// Field roles say what a field means to the site rather than how it is
// edited: which one is the page's title in search results, its share
// image, its alt text. Checks, the editor and Norcube AI read the same
// declaration. The set is closed.
const (
	// RoleSEOTitle is the page's title in search results and the browser
	// tab, when it differs from the page title.
	RoleSEOTitle = "seoTitle"
	// RoleSEODescription is the page's meta description.
	RoleSEODescription = "seoDescription"
	// RoleShareImage is the image shown when the page is shared.
	RoleShareImage = "shareImage"
	// RoleNoindex is a boolean that hides the page from search engines
	// when true, or a select whose values in noindexWhen do.
	RoleNoindex = "noindex"
	// RoleCanonical is the address that should rank instead of the page.
	RoleCanonical = "canonical"
	// RoleDraft is a boolean that marks the page as not published yet
	// when true (or a select, with the values that do in draftWhen).
	RoleDraft = "draft"
	// RoleAlt is the alt text of the one image in the same fields list
	// (an image object: a group or list item holding an image and its
	// text). It may appear once per such list.
	RoleAlt = "alt"
	// RoleCredit is the credit line of the one image in the same fields
	// list: where a stock photo's credit is written when the image does
	// not name the field itself (`credit:`). It may appear once per such
	// list.
	RoleCredit = "credit"
	// RoleNone says the field has no role and is never guessed to have
	// one: how a person records that a guess from its name was wrong.
	RoleNone = "none"
)

// pageRoles are the roles a page has at most one of, in the order they
// are listed.
var pageRoles = []string{RoleSEOTitle, RoleSEODescription, RoleShareImage, RoleNoindex, RoleCanonical, RoleDraft}

// roleTypes are the canonical value types that can hold each role. A
// localized group holds its language fields' type (Field.ValueType). A
// rich text description needs `excerpt` and a select its `noindexWhen`
// or `draftWhen` (Field.HoldsRole).
var roleTypes = map[string][]string{
	RoleSEOTitle:       {TypeText, TypeParagraph},
	RoleSEODescription: {TypeText, TypeParagraph, TypeRichText},
	RoleShareImage:     {TypeImage},
	RoleNoindex:        {TypeBoolean, TypeSelect},
	RoleCanonical:      {TypeLink, TypeText},
	RoleDraft:          {TypeBoolean, TypeSelect},
	RoleAlt:            {TypeText, TypeParagraph},
	RoleCredit:         {TypeText, TypeParagraph, TypeRichText},
}

// PageRoles lists the roles a collection has at most one field for, in
// a stable order: seoTitle, seoDescription, shareImage, noindex,
// canonical, draft.
func PageRoles() []string { return append([]string(nil), pageRoles...) }

// Roles lists every role, page roles first, then alt and credit.
// RoleNone is not a role; RoleValues adds it.
func Roles() []string { return append(PageRoles(), RoleAlt, RoleCredit) }

// RoleValues lists every value `role:` takes: the roles, then none.
func RoleValues() []string { return append(Roles(), RoleNone) }

// KnownRole reports whether r is a value `role:` takes, none included.
func KnownRole(r string) bool { _, ok := roleTypes[r]; return ok || r == RoleNone }

// IsPageRole reports whether r is a role a page has at most one of.
func IsPageRole(r string) bool { _, ok := roleTypes[r]; return ok && r != RoleAlt && r != RoleCredit }

// RoleTypes lists the canonical field types that can hold the role.
func RoleTypes(r string) []string { return append([]string(nil), roleTypes[r]...) }

// RoleAccepts reports whether a field of type t can hold the role. Any
// field can say none.
func RoleAccepts(r, t string) bool {
	if r == RoleNone {
		return true
	}
	for _, want := range roleTypes[r] {
		if Canonical(t) == want {
			return true
		}
	}
	return false
}

// What the site does when a role field is empty (`whenEmpty:`). Saying
// so is the owner's statement about the site's code; it is never
// guessed.
const (
	// WhenEmptyGenerated: the site makes the value per page in code (a
	// share card rendered at build time, a title from the page heading).
	WhenEmptyGenerated = "generated"
	// WhenEmptySiteDefault: the site falls back to one site-wide value.
	WhenEmptySiteDefault = "siteDefault"
)

var whenEmptyValues = []string{WhenEmptyGenerated, WhenEmptySiteDefault}

// whenEmptyRoles are the roles whose empty value a site can fill in
// code. Not alt: alt text describes one image and code cannot write it
// reliably. Not noindex or canonical: empty already means indexable
// and canonical to itself.
var whenEmptyRoles = []string{RoleSEOTitle, RoleSEODescription, RoleShareImage}

// WhenEmptyValues lists the values of `whenEmpty`.
func WhenEmptyValues() []string { return append([]string(nil), whenEmptyValues...) }

// KnownWhenEmpty reports whether v is a value of `whenEmpty`.
func KnownWhenEmpty(v string) bool { return slices.Contains(whenEmptyValues, v) }

// WhenEmptyRoles lists the roles that may declare `whenEmpty`.
func WhenEmptyRoles() []string { return append([]string(nil), whenEmptyRoles...) }

// RoleAllowsWhenEmpty reports whether a field of the role may declare
// `whenEmpty`.
func RoleAllowsWhenEmpty(r string) bool { return slices.Contains(whenEmptyRoles, r) }

// SiteArea reports whether the collection holds site settings
// (navigation, footer, globals) rather than pages. Counts of pages leave
// these documents out.
func (c Collection) SiteArea() bool { return c.Area == AreaSite }

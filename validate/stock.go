package validate

import (
	"slices"
	"strings"

	"github.com/norcubeplatform/cms-schema/report"
	"github.com/norcubeplatform/cms-schema/schema"
)

// stockProblem is one schema.invalid_stock problem of the site's `stock`
// block, with the schema path it is at.
type stockProblem struct {
	report.Problem
	path string
}

// stockProblems checks the site's `stock` block: a mapping of two lists,
// `providers` (ids of schema.StockProviders, each once) and `licenses`
// (ids of schema.StockLicenses, each once), and nothing else.
func stockProblems(raw map[string]any) []stockProblem {
	v, has := raw[schema.StockKey]
	if !has || v == nil {
		return nil
	}
	var out []stockProblem
	add := func(path string, c report.Cause, p report.Params) {
		out = append(out, stockProblem{Problem: report.Problem{Cause: c, Params: &p}, path: path})
	}
	m, ok := v.(map[string]any)
	if !ok {
		add(schema.StockKey, report.CauseStockNotMapping, report.Params{Value: report.FlowValue(v)})
		return out
	}
	for _, k := range sortedMapKeys(m) {
		if k != schema.StockKeyProviders && k != schema.StockKeyLicenses {
			add(schema.StockKey+"."+k, report.CauseStockKeyUnknown, report.Params{Key: k})
		}
	}
	list := func(key string) ([]any, bool) {
		val, has := m[key]
		if !has || val == nil {
			return nil, false
		}
		items, ok := val.([]any)
		if !ok {
			add(schema.StockKey+"."+key, report.CauseStockNotList, report.Params{Key: key, Value: report.FlowValue(val)})
			return nil, false
		}
		return items, true
	}
	if items, ok := list(schema.StockKeyProviders); ok {
		allowed := providerIDs()
		var seen []string
		for i, item := range items {
			at := schema.StockKey + "." + schema.StockKeyProviders + "[" + strconvI(i) + "]"
			s, isText := item.(string)
			s = strings.TrimSpace(s)
			switch {
			case !isText || !schema.KnownStockProvider(schema.StockProvider(s)):
				add(at, report.CauseStockUnknownProvider, report.Params{Value: report.FlowValue(item), Allowed: allowed})
			case slices.Contains(seen, s):
				add(at, report.CauseStockDuplicateProvider, report.Params{Value: s})
			default:
				seen = append(seen, s)
			}
		}
	}
	if items, ok := list(schema.StockKeyLicenses); ok {
		allowed := licenseIDs()
		var seen []string
		for i, item := range items {
			at := schema.StockKey + "." + schema.StockKeyLicenses + "[" + strconvI(i) + "]"
			s, isText := item.(string)
			s = strings.TrimSpace(s)
			switch {
			case !isText || !schema.KnownStockLicense(schema.StockLicense(s)):
				add(at, report.CauseStockInvalidLicense, report.Params{Value: report.FlowValue(item), Allowed: allowed})
			case slices.Contains(seen, s):
				add(at, report.CauseStockDuplicateLicense, report.Params{Value: s})
			default:
				seen = append(seen, s)
			}
		}
	}
	return out
}

func providerIDs() []string {
	var out []string
	for _, p := range schema.StockProviders() {
		out = append(out, string(p))
	}
	return out
}

func licenseIDs() []string {
	var out []string
	for _, l := range schema.StockLicenses() {
		out = append(out, string(l))
	}
	return out
}

// checkStockKnobs checks a field's `stock` and `credit` knobs where they
// stand: both are an image's, and `stock` is a boolean. Where an image's
// credit goes is checked with its siblings (roleCheck.credit).
func checkStockKnobs(file, p, label string, fd schema.Field, f emit) {
	_, hasStock := fd.Raw[schema.KnobStock]
	_, hasCredit := fd.Raw[schema.KnobCredit]
	if schema.Canonical(fd.Type) != schema.TypeImage {
		if hasStock {
			f(file, p, report.RuleSchemaInvalidStock, report.CauseStockNotOnImage, &report.Params{Field: label, Type: fd.Type})
		}
		if hasCredit {
			f(file, p, report.RuleSchemaInvalidStock, report.CauseCreditNotOnImage, &report.Params{Field: label, Type: fd.Type})
		}
		return
	}
	if raw, has := fd.Raw[schema.KnobStock]; has {
		if _, ok := raw.(bool); !ok {
			f(file, p, report.RuleSchemaInvalidStock, report.CauseStockNotBoolean, &report.Params{Field: label, Value: report.FlowValue(raw)})
		}
	}
}

// credit checks where an image writes a stock photo's credit (`credit:`):
// a text, paragraph or rich text field beside it, never itself. A
// localized group is not one: a credit is one line written once.
func (rc *roleCheck) credit(p, label string, fd schema.Field, siblings []schema.Field) {
	raw, has := fd.Raw[schema.KnobCredit]
	if !has {
		return
	}
	name, _ := raw.(string)
	name = strings.TrimSpace(name)
	ok := name != "" && name != fd.Key
	if ok {
		ok = false
		for _, s := range siblings {
			if s.Key == name {
				ok = schema.HoldsCredit(s.Type) && !schema.IsGroup(s.Type)
				break
			}
		}
	}
	if !ok {
		rc.f(rc.file, p, report.RuleSchemaInvalidStock, report.CauseInvalidCredit, &report.Params{Field: label, Value: report.FlowValue(raw)})
	}
}

// creditRole checks a field with `role: credit`: one per fields list,
// beside exactly one image, which names no other credit field.
func (rc *roleCheck) creditRole(p, label string, fd schema.Field, images []schema.Field, creditRole *string) {
	switch {
	case *creditRole != "":
		rc.f(rc.file, p, report.RuleSchemaInvalidStock, report.CauseCreditRoleTwice, &report.Params{Field: label, Other: *creditRole})
		return
	case len(images) != 1:
		rc.f(rc.file, p, report.RuleSchemaInvalidStock, report.CauseCreditRoleImages, &report.Params{Field: label, Count: report.Int(int64(len(images)))})
	case images[0].Credit != "" && images[0].Credit != fd.Key:
		rc.f(rc.file, p, report.RuleSchemaInvalidStock, report.CauseCreditRoleAndCreditKnob, &report.Params{Field: label, Key: images[0].Key, Other: images[0].Credit})
	}
	*creditRole = p
}

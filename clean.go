package main

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	bracketRE  = regexp.MustCompile(`[\(\[\{][^\)\]\}]*[\)\]\}]`)
	toTasteRE  = regexp.MustCompile(`(?i)\bto taste\b`)
	asNeededRE = regexp.MustCompile(`(?i)\b(as needed|as per taste|as per requirement|as required)\b`)
)

// junkHeaders matches lines that are section labels, not ingredients.
var junkHeaders = []string{
	"ingredients for the seasoning",
	"for the seasoning",
	"for tempering",
	"for the tempering",
	"for garnish",
	"for the garnish",
	"for the stuffing",
	"for the filling",
	"for the gravy",
	"for the sauce",
	"for the marinade",
	"for the paste",
	"for the dough",
	"for the batter",
	"for serving",
	"to serve",
	"for cooking",
	"main ingredients",
	"other ingredients",
}

// trailingDescriptors are preparation words that appear at the end of an
// ingredient line and should be stripped from the ingredient name. Longer
// phrases are listed before their sub-phrases so the most specific match wins.
var trailingDescriptors = []string{
	"finely diced",
	"coarsely diced",
	"finely chopped",
	"coarsely chopped",
	"roughly chopped",
	"finely sliced",
	"thinly sliced",
	"thickly sliced",
	"finely",
	"roughly",
	"coarsely",
	"thinly",
	"thickly",
	"thick",
	"cubed",
	"broken",
	"chopped",
	"diced",
	"sliced",
	"peeled",
	"grated",
	"minced",
	"crushed",
	"roasted",
	"fried",
	"boiled",
	"steamed",
	"shredded",
	"cut",
	"halved",
	"quartered",
	"trimmed",
	"cleaned",
	"washed",
	"drained",
	"mashed",
	"ground",
	"powdered",
	"crumbled",
	"beaten",
	"whisked",
	"blended",
}

// cleanIngredientName removes parenthetical notes, preparation suffixes, and
// common section-header phrases. It returns an empty string when the line is
// not a real ingredient.
func cleanIngredientName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	lower := strings.ToLower(name)

	for _, h := range junkHeaders {
		if lower == h || strings.HasPrefix(lower, h) {
			return ""
		}
	}

	// Remove parenthetical / bracketed notes: "(or Cashewnuts)", "(Moongphali)".
	name = bracketRE.ReplaceAllString(name, " ")

	// Remove quantity hints like "to taste" / "as needed" without lowercasing.
	name = toTasteRE.ReplaceAllString(name, "")
	name = asNeededRE.ReplaceAllString(name, "")
	name = strings.TrimSpace(name)

	// Remove trailing preparation descriptors.
	name = stripTrailingDescriptor(name)

	name = strings.TrimSpace(name)
	name = strings.Trim(name, " ,-|•·")
	name = collapseSpaces(name)

	// Remove dangling conjunctions left after descriptor stripping.
	name = strings.TrimSuffix(name, " and")
	name = strings.TrimSuffix(name, " &")
	name = strings.TrimSpace(name)

	// A second pass catches lone descriptors left after removing conjunctions.
	name = stripTrailingDescriptor(name)
	name = strings.TrimSpace(name)

	// Skip fragments like "or cashewnuts" that remain after removing parens.
	if strings.HasPrefix(strings.ToLower(name), "or ") {
		return ""
	}

	// Skip orphaned parentheses fragments from bad CSV splits.
	if hasUnbalancedParens(name) {
		return ""
	}

	if isJunkName(name) {
		return ""
	}
	return name
}

func stripTrailingDescriptor(name string) string {
	lower := strings.ToLower(name)
	for _, d := range trailingDescriptors {
		if lower == d {
			return ""
		}
		for _, prefix := range []string{", " + d, " " + d} {
			if strings.HasSuffix(lower, prefix) {
				return strings.TrimSpace(name[:len(name)-len(prefix)])
			}
		}
	}
	return name
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func hasUnbalancedParens(name string) bool {
	depth := 0
	for _, r := range name {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return true
			}
		}
	}
	return depth != 0
}

func isJunkName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len(name) < 2 {
		return true
	}
	letters := 0
	for _, r := range name {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters == 0
}

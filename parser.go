package main

import (
	"regexp"
	"strings"
)

var quantityRE = regexp.MustCompile(`^(?:(\d+(?:\-\d+)?(?:/\d+)?(?:\.\d+)?)|(\d+\s+\d+/\d+))?(?:(?:\s*-\s*)?\s*(\d+(?:/\d+)?))?(?:\s+(.*)|(.*))$`)

// knownUnits is used to identify the unit token after the quantity.
var knownUnits = map[string]string{
	"cup":         "cup",
	"cups":        "cup",
	"tbsp":        "tablespoon",
	"tablespoon":  "tablespoon",
	"tablespoons": "tablespoon",
	"tsp":         "teaspoon",
	"teaspoon":    "teaspoon",
	"teaspoons":   "teaspoon",
	"g":           "gram",
	"gram":        "gram",
	"grams":       "gram",
	"kg":          "kg",
	"kgs":         "kg",
	"ml":          "ml",
	"liter":       "liter",
	"litre":       "liter",
	"piece":       "piece",
	"pieces":      "piece",
	"pinch":       "pinch",
	"pinches":     "pinch",
	"sprig":       "sprig",
	"sprigs":      "sprig",
	"clove":       "clove",
	"cloves":      "clove",
	"bunch":       "bunch",
	"bunches":     "bunch",
	"slice":       "slice",
	"slices":      "slice",
	"handful":     "handful",
	"handfuls":    "handful",
	"drop":        "drop",
	"drops":       "drop",
	"can":         "can",
	"cans":        "can",
	"ounce":       "ounce",
	"ounces":      "ounce",
	"pound":       "pound",
	"pounds":      "pound",
}

// parseIngredientLine parses a single ingredient string into quantity, unit,
// and name. It applies alias translation and name cleanup.
func parseIngredientLine(line string) Ingredient {
	line = strings.TrimSpace(line)
	line = strings.Trim(line, "-–•·*•·")
	if line == "" {
		return Ingredient{Name: ""}
	}

	// Clean up common noisy markers and unicode fractions.
	line = strings.ReplaceAll(line, "½", "1/2")
	line = strings.ReplaceAll(line, "¼", "1/4")
	line = strings.ReplaceAll(line, "¾", "3/4")
	line = strings.ReplaceAll(line, "⅓", "1/3")
	line = strings.ReplaceAll(line, "⅔", "2/3")
	line = strings.ReplaceAll(line, "—", "-")

	m := quantityRE.FindStringSubmatch(line)
	if m == nil {
		name := cleanIngredientName(translateIngredient(line))
		return Ingredient{Name: name}
	}

	var qty string
	for _, g := range m[1:4] {
		if g != "" {
			qty = strings.TrimSpace(g)
			break
		}
	}

	rest := m[4]
	if rest == "" {
		rest = m[5]
	}
	rest = strings.TrimSpace(rest)

	var unit string
	fields := strings.Fields(rest)
	if len(fields) > 0 {
		first := strings.ToLower(strings.Trim(fields[0], ","))
		if u, ok := knownUnits[first]; ok {
			unit = u
			rest = strings.TrimSpace(strings.TrimPrefix(rest, fields[0]))
		}
	}

	name := cleanIngredientName(translateIngredient(rest))
	return Ingredient{Quantity: qty, Unit: unit, Name: name}
}

// parseIngredients splits a raw ingredient blob into structured ingredients.
func parseIngredients(blob string) []Ingredient {
	blob = strings.ReplaceAll(blob, "\r\n", "\n")
	blob = strings.ReplaceAll(blob, "\\n", "\n")

	var out []Ingredient
	for _, line := range strings.Split(blob, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || isSectionHeader(line) {
			continue
		}

		for _, part := range splitByCommaOutsideParens(line) {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if ing := parseIngredientLine(part); ing.Name != "" {
				out = append(out, ing)
			}
		}
	}

	return out
}

// splitByCommaOutsideParens splits s by commas that are not inside
// parentheses, brackets, or braces.
func splitByCommaOutsideParens(s string) []string {
	var parts []string
	var start int
	depth := 0
	for i, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func hasDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

var (
	stepPrefixRE           = regexp.MustCompile(`^\s*(?:\d+[.):-]\s+|Step\s+\d+[:.-]?\s*)`)
	missingSpaceAfterEndRE = regexp.MustCompile(`([.!?])([A-Z])`)
	sentenceBoundaryRE     = regexp.MustCompile(`[.!?]\s+`)
)

// parseInstructions splits a raw instruction blob into individual steps. It
// splits on newlines first, then further splits multi-sentence lines into
// separate steps.
func parseInstructions(blob string) []string {
	blob = strings.ReplaceAll(blob, "\r\n", "\n")
	blob = strings.ReplaceAll(blob, "\\n", "\n")
	// Replace non-breaking spaces with regular spaces so sentence boundaries
	// like "aside.\u00a0Next" are detected.
	blob = strings.ReplaceAll(blob, "\u00a0", " ")

	var steps []string
	for _, line := range strings.Split(blob, "\n") {
		line = strings.TrimSpace(line)
		line = stepPrefixRE.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		steps = append(steps, splitSentences(line)...)
	}
	return steps
}

// splitSentences splits text into sentence-level steps. It handles missing
// spaces after periods (common in the dataset) and avoids splitting on decimal
// numbers by re-joining fragments that start with a digit.
func splitSentences(text string) []string {
	// Add a space after sentence-ending punctuation when it is immediately
	// followed by an uppercase letter, e.g. "colander.Pass" -> "colander. Pass".
	text = missingSpaceAfterEndRE.ReplaceAllString(text, "$1 $2")

	raw := sentenceBoundaryRE.Split(text, -1)
	var out []string
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		// Trim trailing sentence-ending punctuation.
		s = strings.TrimRight(s, ".!?,;")
		// If a fragment starts with a digit, it is likely the second half of a
		// decimal ("1.5 minutes"); merge it back into the previous step.
		if len(out) > 0 && len(s) > 0 && s[0] >= '0' && s[0] <= '9' {
			out[len(out)-1] = out[len(out)-1] + "." + s
			continue
		}
		out = append(out, s)
	}
	return out
}

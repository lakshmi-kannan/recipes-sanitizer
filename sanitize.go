package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// Sanitize reads a raw cuisines CSV from r and writes a sanitized CSV to w.
func Sanitize(r io.Reader, w io.Writer) error {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true

	rows, err := cr.ReadAll()
	if err != nil {
		return fmt.Errorf("read csv: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}

	colIdx := make(map[string]int, len(rows[0]))
	for i, h := range rows[0] {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(row []string, name string) string {
		idx, ok := colIdx[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	cw := csv.NewWriter(w)
	defer cw.Flush()

	header := []string{"name", "image_url", "description", "cuisine", "course", "diet", "prep_time", "ingredients", "instructions"}
	if err := cw.Write(header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for i, row := range rows[1:] {
		raw := RawRecipe{
			Index:        i,
			Name:         get(row, "name"),
			ImageURL:     get(row, "image_url"),
			Description:  get(row, "description"),
			Cuisine:      get(row, "cuisine"),
			Course:       get(row, "course"),
			Diet:         get(row, "diet"),
			PrepTime:     get(row, "prep_time"),
			Ingredients:  get(row, "ingredients"),
			Instructions: get(row, "instructions"),
		}

		cleaned := cleanRecipe(raw)
		if cleaned.Skip {
			continue
		}

		out := []string{
			cleaned.Name,
			cleaned.ImageURL,
			cleaned.Description,
			cleaned.Cuisine,
			cleaned.Course,
			cleaned.Diet,
			cleaned.PrepTime,
			formatIngredients(cleaned.Ingredients),
			formatInstructions(cleaned.Instructions),
		}
		if err := cw.Write(out); err != nil {
			return fmt.Errorf("write row: %w", err)
		}
	}

	return nil
}

func cleanRecipe(raw RawRecipe) CleanedRecipe {
	cr := CleanedRecipe{
		Index:        raw.Index,
		Name:         normalizeText(raw.Name),
		ImageURL:     strings.TrimSpace(raw.ImageURL),
		Description:  normalizeText(raw.Description),
		Cuisine:      normalizeField(raw.Cuisine),
		Course:       normalizeField(raw.Course),
		Diet:         normalizeField(raw.Diet),
		PrepTime:     normalizeField(raw.PrepTime),
		Ingredients:  parseIngredients(raw.Ingredients),
		Instructions: parseInstructions(raw.Instructions),
	}

	if shouldSkipCuisine(cr.Cuisine) {
		cr.Skip = true
		return cr
	}
	if cr.Name == "" && len(cr.Ingredients) == 0 && len(cr.Instructions) == 0 {
		cr.Skip = true
		return cr
	}

	return cr
}

func formatIngredients(ings []Ingredient) string {
	var parts []string
	for _, ing := range ings {
		parts = append(parts, fmt.Sprintf("%s | %s | %s", ing.Name, ing.Quantity, ing.Unit))
	}
	return strings.Join(parts, "\n")
}

func formatInstructions(steps []string) string {
	return strings.Join(steps, "\n")
}

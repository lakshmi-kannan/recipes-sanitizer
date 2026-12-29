package main

// RawRecipe is a single row from the raw cuisines CSV.
type RawRecipe struct {
	Index        int
	Name         string
	ImageURL     string
	Description  string
	Cuisine      string
	Course       string
	Diet         string
	PrepTime     string
	Ingredients  string
	Instructions string
}

// Ingredient is a structured ingredient line.
type Ingredient struct {
	Quantity string
	Unit     string
	Name     string
}

// CleanedRecipe is the deterministic cleaned version of a raw row.
type CleanedRecipe struct {
	Index        int
	Name         string
	ImageURL     string
	Description  string
	Cuisine      string
	Course       string
	Diet         string
	PrepTime     string
	Ingredients  []Ingredient
	Instructions []string
	Skip         bool
}

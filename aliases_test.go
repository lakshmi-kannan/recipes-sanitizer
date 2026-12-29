package main

import (
	"testing"
)

func TestTranslateIngredient(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"aloo", "potato"},
		{"jeera", "cumin seeds"},
		{"dahi", "yogurt"},
		{"hari mirch", "green chilli"},
		{"2 cups haldi powder", "2 cups turmeric powder"},
		{"chopped dhania leaves", "chopped coriander leaves"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := translateIngredient(tt.input)
			if got != tt.want {
				t.Errorf("translateIngredient(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestShouldSkipCuisine(t *testing.T) {
	if !shouldSkipCuisine("Italian") {
		t.Error("expected Italian to be skipped")
	}
	if shouldSkipCuisine("North Indian Recipes") {
		t.Error("expected North Indian to be kept")
	}
}

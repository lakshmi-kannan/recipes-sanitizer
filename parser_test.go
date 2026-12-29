package main

import (
	"reflect"
	"testing"
)

func TestParseIngredientLine(t *testing.T) {
	tests := []struct {
		input    string
		expected Ingredient
	}{
		{"2 cups rice", Ingredient{Quantity: "2", Unit: "cup", Name: "rice"}},
		{"1/2 teaspoon turmeric powder", Ingredient{Quantity: "1/2", Unit: "teaspoon", Name: "turmeric powder"}},
		{"1-1/2 cups whole wheat flour", Ingredient{Quantity: "1-1/2", Unit: "cup", Name: "whole wheat flour"}},
		{"salt to taste", Ingredient{Quantity: "", Unit: "", Name: "salt"}},
		{"  aloo  ", Ingredient{Quantity: "", Unit: "", Name: "potato"}},
		{"3 tablespoons dahi", Ingredient{Quantity: "3", Unit: "tablespoon", Name: "yogurt"}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseIngredientLine(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("parseIngredientLine(%q) = %+v, want %+v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestParseIngredients(t *testing.T) {
	blob := "2 cups rice\n1 tsp jeera\naloo\nFor tempering:\n2 tbsp oil"
	got := parseIngredients(blob)
	want := []Ingredient{
		{Quantity: "2", Unit: "cup", Name: "rice"},
		{Quantity: "1", Unit: "teaspoon", Name: "cumin seeds"},
		{Quantity: "", Unit: "", Name: "potato"},
		{Quantity: "2", Unit: "tablespoon", Name: "oil"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseIngredients mismatch\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestParseInstructions(t *testing.T) {
	blob := "1. Wash the rice.\n2. Boil water.\n\n3. Serve hot."
	got := parseInstructions(blob)
	want := []string{"Wash the rice", "Boil water", "Serve hot"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseInstructions mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func TestParseIngredientsHandlesParentheses(t *testing.T) {
	blob := "2 Potato (Aloo), peeled, cubed and boiled\n1 cup Methi Leaves (Fenugreek Leaves), chopped\nIngredients for the seasoning\n2 teaspoons Oil, as needed\nSalt, as per taste"
	got := parseIngredients(blob)
	want := []Ingredient{
		{Quantity: "2", Unit: "", Name: "potato"},
		{Quantity: "1", Unit: "cup", Name: "fenugreek leaves"},
		{Quantity: "2", Unit: "teaspoon", Name: "oil"},
		{Quantity: "", Unit: "", Name: "salt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseIngredients mismatch\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestParseInstructionsSplitsSentences(t *testing.T) {
	blob := "Boil water. Drain it.Pass cold water. Simmer for 1.5 minutes. Serve hot."
	got := parseInstructions(blob)
	want := []string{
		"Boil water",
		"Drain it",
		"Pass cold water",
		"Simmer for 1.5 minutes",
		"Serve hot",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseInstructions mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func TestParseInstructionsHandlesNonBreakingSpace(t *testing.T) {
	blob := "Cook the bhindi.\u00a0Next we will roast the potatoes. Serve hot."
	got := parseInstructions(blob)
	want := []string{
		"Cook the bhindi",
		"Next we will roast the potatoes",
		"Serve hot",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseInstructions mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

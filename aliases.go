package main

import (
	"strings"
)

// phraseAliases maps common multi-word Indian ingredient names/phrases to
// plain-English equivalents.
var phraseAliases = map[string]string{
	"hari mirch":       "green chilli",
	"sookhi lal mirch": "red chilli",
	"lal mirch":        "red chilli",
	"kali mirch":       "black pepper",
	"safed mirch":      "white pepper",
	"adrak lasan":      "ginger garlic",
	"adrak lehsun":     "ginger garlic",
	"dahi":             "yogurt",
	"curd":             "yogurt",
	"haldi":            "turmeric",
	"jeera":            "cumin seeds",
	"shah jeera":       "caraway seeds",
	"rai":              "mustard seeds",
	"sarson":           "mustard seeds",
	"hing":             "asafoetida",
	"garam masala":     "garam masala",
	"chaat masala":     "chaat masala",
	"amchur":           "mango powder",
	"anardana":         "pomegranate seeds",
	"besan":            "gram flour",
	"maida":            "all-purpose flour",
	"atta":             "whole wheat flour",
	"sooji":            "semolina",
	"rava":             "semolina",
	"poha":             "flattened rice",
	"sabudana":         "tapioca pearls",
	"urad dal":         "split black lentils",
	"moong dal":        "split yellow lentils",
	"toor dal":         "pigeon peas",
	"chana dal":        "split bengal gram",
	"masoor dal":       "red lentils",
	"dal":              "lentils",
	"aloo":             "potato",
	"gobi":             "cauliflower",
	"bhindi":           "okra",
	"baingan":          "eggplant",
	"karela":           "bitter gourd",
	"lauki":            "bottle gourd",
	"tinda":            "apple gourd",
	"parwal":           "pointed gourd",
	"seem":             "broad beans",
	"sem":              "broad beans",
	"matar":            "peas",
	"chana":            "chickpeas",
	"chole":            "chickpeas",
	"rajma":            "kidney beans",
	"lobia":            "black-eyed peas",
	"makkai":           "corn",
	"makki":            "cornmeal",
	"bajra":            "pearl millet",
	"jowar":            "sorghum",
	"tamarind":         "tamarind",
	"imli":             "tamarind",
	"nariyal":          "coconut",
	"kopra":            "dried coconut",
	"til":              "sesame seeds",
	"mawa":             "khoya",
	"khoya":            "khoya",
	"paneer":           "cottage cheese",
	"elaichi":          "cardamom",
	"laung":            "cloves",
	"kali elaichi":     "black cardamom",
	"dalchini":         "cinnamon",
	"tej patta":        "bay leaf",
	"kadhi patta":      "curry leaves",
	"curry patta":      "curry leaves",
	"sont":             "dry ginger",
	"saunf":            "fennel seeds",
	"ajwain":           "carom seeds",
	"methi":            "fenugreek",
	"kasuri methi":     "dried fenugreek leaves",
	"pudina":           "mint leaves",
	"dhania":           "coriander",
	"sabzi":            "vegetables",
	"subzi":            "vegetables",
	"kheer":            "pudding",
	"halwa":            "halwa",
	"chutney":          "chutney",
	"achaar":           "pickle",
	"ghee":             "ghee",
	"sarson ka saag":   "mustard greens",
	"palak":            "spinach",
	"saag":             "leafy greens",
	"mooli":            "radish",
	"muli":             "radish",
	"shimla mirch":     "capsicum",
	"simla mirch":      "capsicum",
	"patta gobi":       "cabbage",
	"band gobi":        "cabbage",
	"arbi":             "colocasia",
	"arvi":             "colocasia",
	"suran":            "yam",
	"jimikand":         "elephant foot yam",
	"kathal":           "jackfruit",
	"phal":             "fruit",
	"sabut masoor":     "whole red lentils",
	"sabut moong":      "whole green gram",
	"hari moong":       "green gram",
	"chaulai":          "amaranth leaves",
	"bathua":           "bathua leaves",
	"kala namak":       "black salt",
	"sendha namak":     "rock salt",
	"namak":            "salt",
	"cheeni":           "sugar",
	"shakkar":          "jaggery",
	"gud":              "jaggery",
	"tel":              "oil",
}

// wordAliases maps individual non-English words to English ingredients.
var wordAliases = map[string]string{
	"aloo":     "potato",
	"gobi":     "cauliflower",
	"bhindi":   "okra",
	"baingan":  "eggplant",
	"karela":   "bitter gourd",
	"lauki":    "bottle gourd",
	"tinda":    "apple gourd",
	"parwal":   "pointed gourd",
	"shimla":   "capsicum",
	"simla":    "capsicum",
	"mirch":    "chilli",
	"mirchi":   "chilli",
	"adrak":    "ginger",
	"lehsun":   "garlic",
	"lasan":    "garlic",
	"lahsun":   "garlic",
	"piyaaz":   "onion",
	"pyaaz":    "onion",
	"pyaz":     "onion",
	"kanda":    "onion",
	"tamatar":  "tomato",
	"dahi":     "yogurt",
	"curd":     "yogurt",
	"haldi":    "turmeric",
	"jeera":    "cumin",
	"rai":      "mustard",
	"sarson":   "mustard",
	"hing":     "asafoetida",
	"besan":    "gram flour",
	"maida":    "all-purpose flour",
	"atta":     "wheat flour",
	"sooji":    "semolina",
	"rava":     "semolina",
	"poha":     "flattened rice",
	"sabudana": "tapioca pearls",
	"urad":     "black lentil",
	"moong":    "green gram",
	"toor":     "pigeon pea",
	"chana":    "chickpea",
	"matar":    "peas",
	"rajma":    "kidney bean",
	"lobia":    "black-eyed pea",
	"makkai":   "corn",
	"makki":    "cornmeal",
	"bajra":    "pearl millet",
	"jowar":    "sorghum",
	"imli":     "tamarind",
	"nariyal":  "coconut",
	"kopra":    "dried coconut",
	"til":      "sesame",
	"paneer":   "cottage cheese",
	"elaichi":  "cardamom",
	"laung":    "cloves",
	"dalchini": "cinnamon",
	"tej":      "bay",
	"patta":    "leaf",
	"kadhi":    "curry",
	"pudina":   "mint",
	"dhania":   "coriander",
	"saunf":    "fennel",
	"ajwain":   "carom",
	"methi":    "fenugreek",
	"kasuri":   "dried",
	"ghee":     "ghee",
	"palak":    "spinach",
	"saag":     "greens",
	"mooli":    "radish",
	"muli":     "radish",
	"arbi":     "colocasia",
	"arvi":     "colocasia",
	"suran":    "yam",
	"jimikand": "elephant foot yam",
	"kathal":   "jackfruit",
	"kala":     "black",
	"namak":    "salt",
	"cheeni":   "sugar",
	"shakkar":  "jaggery",
	"gud":      "jaggery",
	"tel":      "oil",
	"amchur":   "mango powder",
	"anardana": "pomegranate seed",
	"chaat":    "chaat",
}

// translateIngredient normalizes an ingredient name using phrase and word
// aliases. It preserves words it does not recognize.
func translateIngredient(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.Trim(name, "-–•*•·")
	if name == "" {
		return ""
	}

	// Phrase-level substitution first.
	for from, to := range phraseAliases {
		if name == from {
			return to
		}
		if strings.Contains(name, from) {
			name = strings.ReplaceAll(name, from, to)
		}
	}

	// Word-level substitution.
	words := strings.Fields(name)
	for i, w := range words {
		w = strings.Trim(w, "(),")
		if to, ok := wordAliases[w]; ok {
			words[i] = to
		}
	}
	name = strings.Join(words, " ")

	return strings.TrimSpace(name)
}

// nonIndianCuisines contains substrings that indicate a recipe is not Indian.
var nonIndianCuisines = []string{
	"italian", "mexican", "chinese", "thai", "japanese", "korean",
	"vietnamese", "french", "spanish", "greek", "mediterranean",
	"moroccan", "turkish", "ethiopian", "american", "continental",
	"lebanese", "persian", "iraqi", "iranian", "arabian", "saudi",
	"pakistani", "afghan", "nepalese",
}

// shouldSkipCuisine returns true if the cuisine field clearly indicates a
// non-Indian recipe.
func shouldSkipCuisine(cuisine string) bool {
	c := strings.ToLower(strings.TrimSpace(cuisine))
	for _, nc := range nonIndianCuisines {
		if strings.Contains(c, nc) {
			return true
		}
	}
	return false
}

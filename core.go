package main

import "fmt"

// Edible flowers guide core: confirmed species, unsprayed source, allergy
// family and modest pieces-per-serving. Never blesses florist/wild flowers.

type flowerInfo struct {
	piecesPerServing float64
	flavour          string
	family           string
	caution          string
	extraWarning     string
}

var flowers = map[string]flowerInfo{
	"nasturtium":       {6, "peppery", "tropaeolaceae", "low", ""},
	"calendula":        {12, "mildly_bitter", "asteraceae", "low", "remove_parts"},
	"pansy":            {4, "mild_grassy", "violaceae", "low", ""},
	"hibiscus":         {2, "tart_cranberry", "malvaceae", "low", ""},
	"lavender":         {1, "floral_perfumed", "lamiaceae", "moderate", "lavender_little"},
	"zucchini_blossom": {1, "mild_squash", "cucurbitaceae", "low", "remove_parts"},
	"rose":             {8, "sweet_floral", "rosaceae", "low", "remove_parts"},
	"chamomile":        {4, "apple_honey", "asteraceae", "moderate", ""},
	"elderflower":      {1, "muscat_floral", "adoxaceae", "moderate", "elderflower_cook"},
	"borage":           {6, "cucumber", "boraginaceae", "moderate", "borage_occasional"},
}

type MainInput struct {
	Flower    string  `json:"flower"`
	Servings  float64 `json:"servings"`
	Source    string  `json:"source"`
	Confirmed string  `json:"confirmed"`
	Allergy   string  `json:"allergy"`
}

type MainResult struct {
	Flower           string   `json:"flower"`
	Verdict          string   `json:"verdict"`
	PiecesPerServing float64  `json:"pieces_per_serving"`
	PiecesTotal      float64  `json:"pieces_total"`
	Flavour          string   `json:"flavour"`
	CautionLevel     string   `json:"caution_level"`
	Warnings         []string `json:"warnings"`
}

func demoInput() MainInput {
	return MainInput{Flower: "nasturtium", Servings: 4, Source: "own_garden_no_spray",
		Confirmed: "confirmed", Allergy: "none"}
}

func planMain(in MainInput) (MainResult, error) {
	info, ok := flowers[in.Flower]
	if !ok {
		return MainResult{}, fmt.Errorf("unknown flower: %s", in.Flower)
	}
	if in.Servings <= 0 || in.Servings > 100 {
		return MainResult{}, fmt.Errorf("servings must be between 1 and 100")
	}
	switch in.Source {
	case "own_garden_no_spray", "trusted_grower", "florist", "wild", "roadside":
	default:
		return MainResult{}, fmt.Errorf("invalid source: %s", in.Source)
	}
	if in.Confirmed != "confirmed" && in.Confirmed != "unconfirmed" {
		return MainResult{}, fmt.Errorf("invalid confirmed: %s", in.Confirmed)
	}
	switch in.Allergy {
	case "none", "asteraceae", "pollen", "other":
	default:
		return MainResult{}, fmt.Errorf("invalid allergy: %s", in.Allergy)
	}
	warnings := []string{"only_confirmed", "no_pesticides", "allergy_caution"}
	verdict := "ok_small_amounts"
	if info.caution == "moderate" {
		verdict = "caution"
	}
	if in.Source == "florist" {
		verdict = "do_not_use"
		warnings = append(warnings, "florist_sprayed")
	}
	if in.Source == "wild" || in.Source == "roadside" {
		verdict = "do_not_use"
		warnings = append(warnings, "wild_misid")
	}
	if in.Confirmed != "confirmed" {
		verdict = "do_not_use"
		warnings = append(warnings, "unconfirmed")
	}
	if in.Allergy == "asteraceae" && info.family == "asteraceae" {
		verdict = "do_not_use"
		warnings = append(warnings, "asteraceae_allergy")
	}
	if in.Allergy == "pollen" && verdict != "do_not_use" {
		verdict = "caution"
		warnings = append(warnings, "pollen_allergy")
	}
	if info.extraWarning != "" {
		warnings = append(warnings, info.extraWarning)
	}
	total := info.piecesPerServing * in.Servings
	if verdict == "do_not_use" {
		total = 0
	}
	return MainResult{
		Flower: in.Flower, Verdict: verdict,
		PiecesPerServing: info.piecesPerServing, PiecesTotal: total,
		Flavour: info.flavour, CautionLevel: info.caution, Warnings: warnings,
	}, nil
}

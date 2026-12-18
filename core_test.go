package main

import "testing"

func TestDemoNasturtium(t *testing.T) {
	res, err := planMain(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "ok_small_amounts" || res.PiecesTotal != 24 || res.PiecesPerServing != 6 {
		t.Fatalf("demo: %+v", res)
	}
}

func TestDoNotUseCases(t *testing.T) {
	for _, mutate := range []func(*MainInput){
		func(in *MainInput) { in.Source = "florist" },
		func(in *MainInput) { in.Source = "wild" },
		func(in *MainInput) { in.Source = "roadside" },
		func(in *MainInput) { in.Confirmed = "unconfirmed" },
		func(in *MainInput) { in.Flower = "calendula"; in.Allergy = "asteraceae" },
		func(in *MainInput) { in.Flower = "chamomile"; in.Allergy = "asteraceae" },
	} {
		in := demoInput()
		mutate(&in)
		res, err := planMain(in)
		if err != nil {
			t.Fatal(err)
		}
		if res.Verdict != "do_not_use" || res.PiecesTotal != 0 {
			t.Fatalf("expected do_not_use, got %+v", res)
		}
	}
}

func TestCautionFlowers(t *testing.T) {
	for _, f := range []string{"borage", "elderflower", "lavender", "chamomile"} {
		in := demoInput()
		in.Flower = f
		res, _ := planMain(in)
		if res.Verdict != "caution" || res.CautionLevel != "moderate" {
			t.Fatalf("%s: %+v", f, res)
		}
	}
	in := demoInput()
	in.Allergy = "pollen"
	res, _ := planMain(in)
	if res.Verdict != "caution" {
		t.Fatalf("pollen: %+v", res)
	}
}

func TestValidation(t *testing.T) {
	for _, mutate := range []func(*MainInput){
		func(in *MainInput) { in.Flower = "foxglove" },
		func(in *MainInput) { in.Servings = 0 },
		func(in *MainInput) { in.Source = "supermarket_bouquet" },
		func(in *MainInput) { in.Confirmed = "maybe" },
		func(in *MainInput) { in.Allergy = "nuts" },
	} {
		in := demoInput()
		mutate(&in)
		if _, err := planMain(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

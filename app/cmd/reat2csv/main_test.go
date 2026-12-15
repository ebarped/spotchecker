package main

import "testing"

func TestAppendExtraAddsMissingSinatura(t *testing.T) {
	rows := []map[string]string{{
		"sinatura":      "R-CO-003225",
		"denominacion":  "EL PESCADOR II",
		"tipoloxia":     "Restaurantes",
		"direccion":     "Médico Rodríguez, 15",
		"concello":      "A CORUÑA",
		"provincia":     "A CORUÑA",
		"codigo_postal": "15004",
	}}

	rest, alox := appendExtra(rows, nil, nil, nil, []string{"R-CO-003225"}, 0, 0)
	if len(rest) != 1 || len(alox) != 0 {
		t.Fatalf("records = %d restaurants, %d accommodations; want 1 and 0", len(rest), len(alox))
	}
	got := rest[0]
	if got.id != "R-CO-003225" || got.name != "EL PESCADOR II" {
		t.Errorf("record = %+v, want the extra sinatura", got)
	}
	if got.category != "restaurant" {
		t.Errorf("category = %q, want restaurant", got.category)
	}
	if got.municipality != "A Coruña" || got.province != "A Coruña" {
		t.Errorf("place = %q/%q, want A Coruña/A Coruña", got.municipality, got.province)
	}
	if got.postalCode != "15004" {
		t.Errorf("postal code = %q, want 15004", got.postalCode)
	}
}

func TestAppendExtraSkipsAlreadySelected(t *testing.T) {
	rows := []map[string]string{{
		"sinatura":     "V-CO-1",
		"denominacion": "YA SELECCIONADO",
	}}
	rest := []record{{id: "V-CO-1", name: "ORIGINAL"}}

	got, _ := appendExtra(rows, nil, rest, nil, []string{"V-CO-1"}, 0, 0)
	if len(got) != 1 || got[0].name != "ORIGINAL" {
		t.Errorf("records = %+v, want the original untouched", got)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty("  ", "-second", "third"); got != "-second" {
		t.Errorf("firstNonEmpty = %q, want -second", got)
	}
	if got := firstNonEmpty("", "  "); got != "" {
		t.Errorf("firstNonEmpty = %q, want empty", got)
	}
}

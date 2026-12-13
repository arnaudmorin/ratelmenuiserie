package content

import "testing"

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Portes d'entrée":          "portes-d-entree",
		"Meubles de salle de bain": "meubles-de-salle-de-bain",
		"  Rénovation d’abri  ":    "renovation-d-abri",
		"Cubes dessertes (x2) !":   "cubes-dessertes-x2",
	} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

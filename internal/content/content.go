// Package content loads and checks the editable files of the site:
// content/site.yaml (texts and contact details) and
// content/realisations.yaml (the projects and their photos).
package content

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"gopkg.in/yaml.v3"
)

// Site is content/site.yaml.
type Site struct {
	Entreprise Entreprise `yaml:"entreprise"`
	Accueil    Accueil    `yaml:"accueil"`
	Services   Services   `yaml:"services"`
	Etapes     Etapes     `yaml:"etapes"`
	Artisan    Artisan    `yaml:"artisan"`
	Contact    Contact    `yaml:"contact"`
	Mentions   Mentions   `yaml:"mentions"`
}

type Mentions struct {
	Hebergeur string `yaml:"hebergeur"`
}

type Entreprise struct {
	Nom           string   `yaml:"nom"`
	Gerant        string   `yaml:"gerant"`
	Metier        string   `yaml:"metier"`
	Telephone     string   `yaml:"telephone"`
	TelephoneLien string   `yaml:"telephone_lien"`
	Email         string   `yaml:"email"`
	Adresse       []string `yaml:"adresse"`
	Horaires      string   `yaml:"horaires"`
	Zone          string   `yaml:"zone"`
	Assurance     string   `yaml:"assurance"`
	Siret         string   `yaml:"siret"`
	Depuis        string   `yaml:"depuis"`
}

type Accueil struct {
	Surtitre string    `yaml:"surtitre"`
	Titre    string    `yaml:"titre"`
	Texte    string    `yaml:"texte"`
	Photo    string    `yaml:"photo"`
	Legende  string    `yaml:"legende"`
	Chiffres []Chiffre `yaml:"chiffres"`
}

type Chiffre struct {
	Valeur string `yaml:"valeur"`
	Texte  string `yaml:"texte"`
}

type Services struct {
	Titre string    `yaml:"titre"`
	Intro string    `yaml:"intro"`
	Liste []Service `yaml:"liste"`
}

type Service struct {
	Titre    string   `yaml:"titre"`
	Texte    string   `yaml:"texte"`
	Photo    string   `yaml:"photo"`
	Exemples []string `yaml:"exemples"`
}

type Etapes struct {
	Titre string  `yaml:"titre"`
	Liste []Etape `yaml:"liste"`
}

type Etape struct {
	Titre string `yaml:"titre"`
	Texte string `yaml:"texte"`
}

type Artisan struct {
	Titre    string   `yaml:"titre"`
	Texte    []string `yaml:"texte"`
	Essences []string `yaml:"essences"`
}

type Contact struct {
	Titre string `yaml:"titre"`
	Texte string `yaml:"texte"`
}

// Projet is one entry of content/realisations.yaml.
type Projet struct {
	Titre       string   `yaml:"titre"`
	Categorie   string   `yaml:"categorie"`
	Description string   `yaml:"description"`
	Accueil     bool     `yaml:"accueil"`
	Photos      []string `yaml:"photos"`

	// Slug is derived from the title, unique among projects.
	Slug string `yaml:"-"`
}

// Categorie is one of the fixed project categories.
type Categorie struct {
	Cle     string
	Libelle string
}

// Categories lists the categories in display order. The keys are what
// realisations.yaml uses.
var Categories = []Categorie{
	{"mobilier", "Mobilier"},
	{"rangements", "Placards et dressings"},
	{"cuisine-bain", "Cuisines et salles de bain"},
	{"interieur", "Portes et boiseries"},
	{"exterieur", "Extérieur"},
}

// CategorieLibelle returns the label of a category key.
func CategorieLibelle(cle string) string {
	for _, c := range Categories {
		if c.Cle == cle {
			return c.Libelle
		}
	}
	return cle
}

// Content is everything the site shows.
type Content struct {
	Site    Site
	Projets []Projet
	// Dir is the content directory; photos are in Dir/photos.
	Dir string

	photoExists func(name string) bool
}

// PhotoDir returns the directory holding the original photos.
func (c *Content) PhotoDir() string { return filepath.Join(c.Dir, "photos") }

// Load reads and checks the content directory. The returned error lists
// every problem found, in French, so it can be shown as is to the person
// editing the files.
func Load(dir string) (*Content, error) {
	return LoadWith(dir, func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, "photos", name))
		return err == nil
	})
}

// LoadWith is Load with another way to tell whether a photo exists: the
// server checks the built photos, as the originals are not deployed.
func LoadWith(dir string, photoExists func(name string) bool) (*Content, error) {
	c := &Content{Dir: dir, photoExists: photoExists}
	var errs []error

	if err := readYAML(filepath.Join(dir, "site.yaml"), &c.Site); err != nil {
		errs = append(errs, err)
	}
	if err := readYAML(filepath.Join(dir, "realisations.yaml"), &c.Projets); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if err := c.check(); err != nil {
		return nil, err
	}
	return c, nil
}

func readYAML(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%s : fichier illisible (%v)", filepath.Base(path), err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s : %s", filepath.Base(path), frenchYAMLError(err))
	}
	return nil
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// frenchYAMLError makes yaml errors a bit more readable for a non developer.
func frenchYAMLError(err error) string {
	msg := err.Error()
	msg = strings.TrimPrefix(msg, "yaml: ")
	msg = strings.ReplaceAll(msg, "unmarshal errors:\n  ", "")
	msg = yamlLine.ReplaceAllString(msg, "ligne $1")
	hint := ""
	switch {
	case strings.Contains(msg, "not found in type"):
		hint = " (nom de champ inconnu : vérifier l’orthographe)"
	case strings.Contains(msg, "mapping values are not allowed"),
		strings.Contains(msg, "did not find expected key"),
		strings.Contains(msg, "could not find expected ':'"):
		hint = " (vérifier les guillemets et l’alignement des espaces en début de ligne)"
	case strings.Contains(msg, "found character that cannot start any token"):
		hint = " (ne pas utiliser de tabulation : seulement des espaces)"
	}
	return msg + hint
}

func (c *Content) check() error {
	var errs []error
	fail := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	photoExists := func(where, name string) {
		if name == "" {
			fail("%s : photo manquante", where)
			return
		}
		if strings.ContainsAny(name, `/\`) {
			fail("%s : « %s » : indiquer seulement le nom du fichier, sans dossier", where, name)
			return
		}
		if !c.photoExists(name) {
			fail("%s : la photo « %s » n’existe pas dans content/photos (attention aux majuscules et à l’extension)", where, name)
		}
	}

	s := &c.Site
	if s.Entreprise.Nom == "" {
		fail("site.yaml : entreprise.nom est vide")
	}
	if s.Entreprise.Telephone == "" || s.Entreprise.TelephoneLien == "" {
		fail("site.yaml : entreprise.telephone et entreprise.telephone_lien sont obligatoires")
	}
	if s.Accueil.Titre == "" {
		fail("site.yaml : accueil.titre est vide")
	}
	photoExists("site.yaml, accueil", s.Accueil.Photo)
	for i, sv := range s.Services.Liste {
		where := fmt.Sprintf("site.yaml, service n°%d (%s)", i+1, sv.Titre)
		if sv.Titre == "" {
			fail("%s : titre vide", where)
		}
		photoExists(where, sv.Photo)
	}

	if len(c.Projets) == 0 {
		fail("realisations.yaml : aucun projet")
	}
	slugs := map[string]bool{}
	for i := range c.Projets {
		p := &c.Projets[i]
		where := fmt.Sprintf("realisations.yaml, projet n°%d (%s)", i+1, p.Titre)
		if p.Titre == "" {
			fail("%s : titre vide", where)
		}
		known := false
		for _, cat := range Categories {
			known = known || cat.Cle == p.Categorie
		}
		if !known {
			keys := make([]string, len(Categories))
			for j, cat := range Categories {
				keys[j] = cat.Cle
			}
			fail("%s : catégorie « %s » inconnue (choisir parmi : %s)", where, p.Categorie, strings.Join(keys, ", "))
		}
		if len(p.Photos) == 0 {
			fail("%s : aucune photo", where)
		}
		for _, ph := range p.Photos {
			photoExists(where, ph)
		}
		base := Slugify(p.Titre)
		if base == "" {
			base = "projet"
		}
		slug := base
		for n := 2; slugs[slug]; n++ {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		slugs[slug] = true
		p.Slug = slug
	}
	return errors.Join(errs...)
}

// AllPhotos returns every photo name the content refers to, without
// duplicates.
func (c *Content) AllPhotos() []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	add(c.Site.Accueil.Photo)
	for _, s := range c.Site.Services.Liste {
		add(s.Photo)
	}
	for _, p := range c.Projets {
		for _, ph := range p.Photos {
			add(ph)
		}
	}
	return out
}

// Slugify turns "Portes d'entrée" into "portes-d-entree".
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFKD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// accent: drop
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

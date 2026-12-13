# Modifier le site

Tout se fait depuis GitHub, dans le navigateur : pas besoin d’installer quoi
que ce soit. Chaque modification enregistrée (un « commit ») met le site à
jour toute seule en une ou deux minutes.

Tout ce que vous avez à modifier se trouve dans le dossier **`content/`** :

| Fichier | Contenu |
| --- | --- |
| `content/site.yaml` | les textes des pages, le téléphone, l’adresse, les horaires… |
| `content/realisations.yaml` | la liste des réalisations |
| `content/photos/` | les photos |

Ne touchez pas aux autres dossiers.

## Modifier un texte

1. Ouvrir `content/site.yaml` sur GitHub.
2. Cliquer sur le crayon ✏️ en haut à droite du fichier.
3. Modifier le texte **entre les guillemets**.
4. Cliquer sur **Commit changes…**, écrire en une phrase ce qui a changé,
   puis **Commit changes**.

## Ajouter une réalisation

1. **Déposer les photos** : ouvrir le dossier `content/photos`, cliquer sur
   **Add file › Upload files**, glisser les photos, puis **Commit changes**.
   - Donner aux photos un nom simple, sans espace ni accent :
     `table-chene-1.jpg`, `table-chene-2.jpg`…
   - Formats acceptés : JPEG (`.jpg`) ou PNG. Les photos d’iPhone en `.HEIC`
     doivent être converties en JPEG (ou réglage iPhone : *Appareil photo ›
     Formats › Le plus compatible*).
   - Pas besoin de les réduire : le site s’en charge, et retire les
     informations cachées (position GPS, date…).
2. **Ajouter le projet** dans `content/realisations.yaml` (crayon ✏️) : copier
   un bloc existant, le coller **en haut de la liste** et l’adapter :

   ```yaml
   - titre: "Table en chêne"
     categorie: mobilier
     description: "Table de ferme en chêne massif, 8 couverts."
     accueil: true
     photos:
       - table-chene-1.jpg
       - table-chene-2.jpg
   ```

   - `categorie` : `mobilier`, `rangements`, `cuisine-bain`, `interieur` ou
     `exterieur`.
   - `description` : facultatif, on peut supprimer la ligne.
   - `accueil: true` : le projet apparaît aussi sur la page d’accueil (en
     garder 6 ou 9 pour une grille bien remplie). Supprimer la ligne sinon.
   - La première photo est celle qu’on voit dans la liste.
3. **Commit changes**.

## Retirer une réalisation

Supprimer son bloc dans `content/realisations.yaml` (de `- titre:` jusqu’à
la dernière photo). On peut aussi supprimer ses photos du dossier
`content/photos` (ouvrir la photo, menu **…**, **Delete file**).

## Les règles à respecter

Le format de ces fichiers (YAML) est simple mais strict :

- **Le texte toujours entre guillemets** `"…"`. Dans le texte, utiliser
  l’apostrophe ’ ou les guillemets « » plutôt que `"`.
- **Les espaces en début de ligne comptent** : garder exactement le même
  alignement que les lignes voisines. Pas de tabulation.
- Les noms de photos doivent correspondre exactement au fichier, majuscules
  et extension comprises (`Photo.JPG` n’est pas `photo.jpg`).
- Les lignes qui commencent par `#` sont des commentaires : elles ne
  s’affichent pas sur le site.

## Si quelque chose ne va pas

Après chaque commit, GitHub vérifie les fichiers :

- ✅ coche verte : tout va bien, le site est mis à jour ;
- ❌ croix rouge : il y a une erreur. **Le site reste dans son état
  précédent**, rien n’est cassé. Cliquer sur la croix, puis sur
  **Details** : le message indique le fichier, le projet ou la ligne à
  corriger, par exemple :

  ```
  realisations.yaml, projet n°1 (Table en chêne) : la photo « table-chene-1.JPG »
  n’existe pas dans content/photos (attention aux majuscules et à l’extension)
  ```

  Corriger, refaire un commit, et c’est reparti.

Pour annuler une modification : ouvrir l’historique du fichier (bouton
**History**), ou demander de l’aide à Arnaud.

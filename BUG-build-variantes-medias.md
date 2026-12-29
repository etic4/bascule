# Bug : le build ne régénère jamais les variantes d'image

> Note de développement — à corriger plus tard. **Hors documentation utilisateur.**

## Symptôme

Après un `bascule build` (CLI) ou un clic sur **Publier** (`POST /api/build`), le site
généré ne contient que les **images originales** dans `public/medias/`. Les variantes
redimensionnées (`photo-320w.jpg`, `photo-640w.jpg`, `photo-1024w.jpg`) et les
miniatures (`photo-thumb.jpg`) générées à l'upload **disparaissent**.

Conséquences :

- les `srcset` documentés dans `doc/contenu/medias.md` renvoient des 404 ;
- le filtre template `thumb_url` produit une URL `/medias/<base>-thumb<ext>` qui n'existe plus ;
- les miniatures de la galerie d'administration pointent vers des fichiers absents après publication.

## Cause racine

`media.ProcessAll` (qui génère les variantes depuis `medias/`) **n'est jamais appelé**.

### Preuves

- Définition (code mort) : `bascule/pkg/media/media.go:172` — `func ProcessAll(root string, config Config) ([]MediaInfo, error)`.
  `rg -n "ProcessAll" bascule` ne renvoie que `pkg/media/media.go` et `pkg/media/media_test.go` : **aucun appelant en production**.
- Les variantes ne sont produites qu'à l'upload / à l'édition :
  - `SaveUpload` → `ProcessImage` : `bascule/pkg/media/media.go:88` ;
  - `EditImage` → `ProcessImage` : `bascule/pkg/media/media.go:337`.
- `ProcessImage` écrit l'original copié **et** les variantes dans `ProcessedDir` =
  `public/medias` : `bascule/pkg/media/media.go:53-55` et `bascule/pkg/media/media.go:97-169`.
  Autrement dit, les variantes vivent dans `public/`, pas dans `medias/`.
- `ssg.BuildWithOptions` :
  - supprime tout le répertoire de sortie : `bascule/pkg/ssg/build.go:57-63` (`os.RemoveAll(outputDir)`) ;
  - recopie `medias/` **tel quel** (originaux seuls) vers `public/medias/` :
    `bascule/pkg/ssg/build.go:109-119` (`copyDir(mediasDir, mediasDest)`) ;
  - aucune étape de traitement d'image, aucun appel à `media.ProcessAll`.
- Les points d'entrée du build n'appellent pas non plus de traitement média :
  - CLI : `bascule/cmd/bascule/main.go:43-52` (`cmdBuild` → `ssg.Build`) ;
  - Admin : `bascule/pkg/server/handlers.go:386-393` (`HandleBuild` → `ssg.Build`).
- Les paramètres `[medias]` de `site.toml` sont bien lus pour l'upload
  (`loadMediaConfig`, `bascule/pkg/server/handlers.go:701-717`) mais **jamais** pour le build.

### Vérification empirique

Projet `minimal` généré par `bascule init`, avec un fichier `medias/photo.jpg` et des
variantes simulées dans `public/medias/` :

```bash
mkdir -p medias public/medias
printf 'x' > medias/photo.jpg
printf 'variant' > public/medias/photo-320w.jpg
printf 'thumb'   > public/medias/photo-thumb.jpg
bascule build --root .

# Résultat :
#   medias/          -> photo.jpg              (inchangé)
#   public/medias/   -> photo.jpg              (variantes supprimées, non régénérées)
```

## Correctif suggéré

Objectif : à chaque build, régénérer les variantes à partir de `medias/` **après** la
copie des médias et **après** le `RemoveAll` du répertoire de sortie.

Option A (recommandée) — traiter dans le pipeline SSG :

```go
// bascule/pkg/ssg/build.go, après la copie de medias/ (étape 10)
mc := media.Config{
    Widths:           config.Medias.Widths,
    MaxOriginalWidth: config.Medias.MaxOriginalWidth,
    ThumbnailWidth:   config.Medias.ThumbnailWidth,
    JPEGQuality:      config.Medias.JPEGQuality,
}
if len(mc.Widths) == 0 {
    mc = media.DefaultConfig()
}
if _, err := media.ProcessAll(root, mc); err != nil {
    return fmt.Errorf("traitement médias : %w", err)
}
```

- Vérifier l'absence de cycle d'import : `ssg` → `media` est acceptable (`media` n'importe pas `ssg`).
- `ProcessAll` écrit dans `ProcessedDir(root)` = `public/medias`, cohérent avec le build par défaut.
- Attention au build de prévisualisation (`OutputDir: ".preview"`) : `ProcessedDir` est figé
  sur `public/medias`, donc soit rendre le chemin de sortie paramétrable, soit ignorer le
  traitement des variantes en preview.

Option B — traiter à l'upload **et** rendre `medias/` autoritaire :

- écrire les variantes dans `medias/` (à côté des originaux) puis copier simplement le
  dossier au build ; plus simple à raisonner mais modifie l'organisation du disque.

## Tests à ajouter

- Test d'intégration dans `bascule/pkg/ssg/build_test.go` : créer `medias/photo.jpg` (image
  réelle > 320 px), lancer `Build`, vérifier la présence de `public/medias/photo-320w.jpg`
  et `public/medias/photo-thumb.jpg`.
- Test de non-régression : un second build consécutif produit toujours les variantes
  (idempotence après `RemoveAll`).
- Test preview : vérifier le comportement attendu des variantes pour `OutputDir: ".preview"`.

## Documentation à réaligner ensuite

`doc/contenu/medias.md` décrit actuellement le comportement **réel** (variantes produites
uniquement à l'upload, build qui recopie `medias/`). Une fois le correctif appliqué,
remettre à jour cette page pour décrire la génération au build.

# TODO

## Fait

- [x] Séparer les composants spécialisés (`table`, `codeeditor`, `imageview`, `select`, `overlay`) des primitives de base
- [x] Retirer l'exécutable `showcase` du suivi Git et l'ignorer dans `.gitignore`
- [x] Synchroniser le README et les docs avec les packages/imports actuels
- [x] Ajouter une CI GitHub Actions pour formatage, vet, tests et build du showcase
- [x] `ImageView` : `FitFill` à échelles X/Y séparées, rendu découpé, cache sans panic sur les images non comparables
- [x] `Table` : tri non destructif, boutons de réorganisation persistants
- [x] `Input`, `TextArea`, `CodeEditor`, `Select` : dimensions bornées par le parent
- [x] `Input`, `TextArea`, `Select` : option `FillWidth` pour les formulaires fluides
- [x] Invalidation après clic cohérente (`IconButton`, `Sidebar`)
- [x] Utilitaires communs dans `glayout/utils.go`
- [x] Tests : `Frame`, interactions (`Button`, `IconButton`, `Checkbox`, `Switch`, `RadioGroup`, `Tabs`, `Dialog`, `Sidebar`, `Select`, `Table`) via `internal/uitest`
- [x] Tests des layouts et utilitaires publics de `glayout`

## Tests

- [x] Interactions de `Dialog`, `Tabs`, `RadioGroup`, `Checkbox`, `Switch`
- [x] `Toaster` : purge des notifications expirées et configuration de durée
- [x] `Table` : réorganisation par clic sur les boutons, en plus du test de `applyMove`
- [x] `CodeEditor` et `Input` sous contraintes réduites
- [ ] Mesurer la couverture et fixer un seuil minimal
- [ ] Vérifier par test Gio la commande d'invalidation programmée à l'échéance du `Toaster`
- [x] Tester les événements clavier `Changed()` et `Submitted()` des champs
- [ ] Étendre les tests de focus et de zones tactiles aux sélections
- [ ] Ajouter des tests de layout compact pour `Table` et les composants de formulaire

## Qualité du code

- [x] Séparer mesure/calcul et dessin dans `Select` et `ImageView`
- [x] Exposer `Clicked()` comme méthode de lecture des événements ponctuels ; garder `Selected` et `Active` comme champs d'état durables
- [x] Centraliser les marges de `Frame` dans `FrameOverhead`
- [x] Ajouter une configuration `golangci-lint` au projet
- [x] Renommer `NeoFrame` en `Frame` et regrouper l'état dans `FrameState`
- [x] Limiter le rayon à la taille des formes (`Badge`, `Switch`, `ProgressBar`)

## API et thème

- [ ] Fournir un `Shaper` par défaut avec les thèmes ou un constructeur dédié
- [x] Piloter le style par le thème (`HoverLift`, `HoverGrow`, `Press`)
- [x] Ajouter des thèmes nommés par style, dont des thèmes clairs
- [ ] Vérifier le contraste de tous les thèmes par un test
- [ ] Vérifier le rendu de chaque thème dans le showcase, avec un sélecteur de thème
- [x] Ajouter les couleurs `On*` et vérifier leur contraste dans `theme.NeoRounded()`
- [ ] Clarifier les tokens `Shadow.Blur` et `Shadow.Spread` : les implémenter ou les retirer/documenter
- [ ] Mesurer la place réelle dans `Select` pour ouvrir au-dessus ou au-dessous

## Responsive et accessibilité

- [x] Ajouter `FillWidth` aux champs et au `Select`, activé dans le showcase sous 600 dp
- [ ] Créer `components/mobile` : float nav, barre basse, bottom sheet
- [ ] Ajouter un token `MinTouch` (48 dp) au thème
- [ ] Ajouter une navigation adaptative par composition : sidebar desktop, rail tablette, barre basse mobile
- [ ] Ajouter un exemple de table compacte ou de présentation en cartes pour petits écrans
- [ ] Vérifier que hover n'est jamais nécessaire pour comprendre ou utiliser un contrôle
- [ ] Vérifier les tailles minimales des zones tactiles et le comportement avec clavier virtuel

## Plateformes

- [ ] Valider le showcase sur Linux, Windows et macOS
- [ ] Valider Android/iOS avec `gogio`, notamment focus et clavier virtuel
- [ ] Évaluer la cible WebAssembly séparément; documenter les limites expérimentales éventuelles

## Projet

- [x] Ajouter une CI : `go vet`, `go test`, `gofmt -l` et build du showcase
- [x] Ajouter une licence MIT
- [ ] Taguer `v0.1.0` (avant les thèmes) et `v0.2.0`

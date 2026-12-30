#!/usr/bin/env bash
# Refait bascule/licenses/third-party.txt : les licences de tout ce que contient
# l'exécutable. À relancer quand une dépendance Go, ProseMirror ou les icônes changent.
set -euo pipefail
cd "$(dirname "$0")/../bascule"

titre() { printf '\n%s\n%s\n\n' "$(printf '=%.0s' {1..80})" "$1"; }

{
	echo "Bascule contient les logiciels suivants, chacun sous sa licence."
	titre "Go, bibliothèque standard"
	cat "$(go env GOROOT)/LICENSE"
	for os in linux darwin windows; do
		GOOS=$os go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/bascule
	done | sort -u | while read -r module version dossier; do
		titre "$module $version"
		texte=$(find "$dossier" -maxdepth 1 -type f | grep -iE '/(licen[cs]e|copying|notice)[^/]*$' | sort | xargs -r cat)
		[ -n "$texte" ] || { echo "$module : licence introuvable" >&2; exit 1; }
		echo "$texte"
	done
	titre "Lucide, icônes de l'administration"
	cat ui/icons.LICENSE.txt
	titre "ProseMirror et ses dépendances, éditeur de l'administration"
	cat ui/static/vendor/prosemirror.LICENSES.txt
} > licenses/third-party.tmp
mv licenses/third-party.tmp licenses/third-party.txt

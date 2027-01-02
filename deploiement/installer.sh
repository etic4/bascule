#!/usr/bin/env bash
# Prépare un site Bascule et son administration, sur le serveur et sans droits
# d'administrateur. Ce qui les demande (systemd, Caddy) est affiché à la fin.
# Mode d'emploi : https://github.com/etic4/bascule/blob/main/deploiement/README.md
set -euo pipefail
umask 022 # Caddy doit pouvoir lire public/

depot=https://github.com/etic4/bascule

usage() {
	cat <<'U'
Usage :
  installer.sh --domaine <domaine> [options]     installer un site, ou changer ses réglages
  installer.sh --nom <nom>                       voir ce qu'il reste à faire pour ce site
  installer.sh --mise-a-jour [options]           changer la version de Bascule
  installer.sh --desinstaller --nom <nom>        retirer un site du serveur

À lancer sur le serveur, avec un compte ordinaire : ni root, ni sudo. Dans un
terminal, ce qui manque est demandé.

Site :
  --domaine <domaine>   nom de domaine du site, comme exemple.org
  --nom <nom>           nom court du site (défaut : début du domaine)
  --site <dossier>      site existant à copier (défaut : un nouveau site)
  --modele <modèle>     modèle du nouveau site : minimal, blog ou doc (défaut : minimal)
  --port <numéro>       port local de l'administration (défaut : premier libre dès 8090)
  --www, --sans-www     rediriger ou non www.<domaine> vers <domaine> (défaut : non)

Bascule :
  --dossier <dossier>   où tout installer (défaut : ~/bascule-sites)
  --binaire <fichier>   exécutable à utiliser (défaut : téléchargé depuis GitHub)
  --version <version>   version à télécharger, comme v0.1.0 (défaut : la dernière)

Le script peut être relancé sans risque : il n'écrase ni ne supprime jamais le
contenu d'un site, et n'affiche que les étapes qui restent.
U
}
erreur() { echo "Erreur : $*" >&2; exit 1; }
info() { echo "→ $*"; }

action=installer domaine='' nom='' site='' modele='' port='' www='' dossier='' binaire='' version=''
while [ $# -gt 0 ]; do
	case $1 in
		--domaine|--nom|--site|--modele|--port|--dossier|--binaire|--version)
			[ $# -ge 2 ] && [ -n "$2" ] || erreur "$1 demande une valeur"
			printf -v "${1#--}" %s "$2"; shift ;;
		--www) www=oui ;;
		--sans-www) www=non ;;
		--mise-a-jour) action=mise-a-jour ;;
		--desinstaller) action=desinstaller ;;
		-h|--help) usage; exit ;;
		*) usage >&2; erreur "option inconnue : $1" ;;
	esac
	shift
done

[ "$(uname -s)" = Linux ] || erreur "ce script est prévu pour un serveur Linux"
[ "$(id -u)" != 0 ] || erreur "lancez ce script avec un compte ordinaire, sans sudo"

base=$(realpath -m -- "${dossier:-$HOME/bascule-sites}")
# Ces valeurs sont recopiées dans des fichiers de configuration et dans les
# commandes affichées : rien d'autre que des caractères sans effet particulier.
[[ $base =~ ^/[A-Za-z0-9/._-]+$ ]] || erreur "--dossier : lettres sans accent, chiffres, points et tirets seulement"
bin=$base/bin/bascule
# Recopiés à l'identique dans les commandes affichées.
relancer="bash $(printf %q "$0")"
[ "$base" = "$HOME/bascule-sites" ] || relancer="$relancer --dossier $base"

verifier_nom() { [[ $nom =~ ^[a-z][a-z0-9-]{0,30}$ ]] || erreur "--nom : 31 lettres minuscules, chiffres ou tirets au plus, en commençant par une lettre"; }

verifier_domaine() {
	[[ $domaine =~ ^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$ ]] || erreur "--domaine : nom attendu, comme exemple.org"
}

# demander <variable> <question> [défaut] : sans terminal, ne demande rien.
demander() {
	local reponse=''
	[ -z "${!1}" ] || return 0
	if [ -t 0 ]; then
		read -rp "$2${3:+ [$3]} : " reponse || true
	fi
	printf -v "$1" %s "${reponse:-${3:-}}"
}

noms_installes() {
	local f
	for f in "$base"/config/*/reglages; do
		[ ! -f "$f" ] || basename "$(dirname "$f")"
	done
}

# reglage <nom du site> <clé>
reglage() { sed -n "s/^$2=//p" "$base/config/$1/reglages"; }

occupe() { (exec 3<> "/dev/tcp/127.0.0.1/$1") 2> /dev/null; }

# --- Exécutable ---

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# obtenir_binaire place dans $tmp/bascule l'exécutable demandé, vérifié.
obtenir_binaire() {
	if [ -n "$binaire" ]; then
		[ -f "$binaire" ] || erreur "--binaire : « $binaire » n'existe pas"
		cp -- "$binaire" "$tmp/bascule"
	else
		local arch fichier url
		case $(uname -m) in
			x86_64) arch=amd64 ;;
			aarch64) arch=arm64 ;;
			*) erreur "pas d'exécutable pour $(uname -m) : compilez Bascule, puis utilisez --binaire" ;;
		esac
		fichier=bascule-linux-$arch
		url=$depot/releases/latest/download
		if [ -n "$version" ]; then
			[[ $version =~ ^v[0-9A-Za-z.-]+$ ]] || erreur "--version : attendu sous la forme v0.1.0"
			url=$depot/releases/download/$version
		fi
		command -v curl > /dev/null || erreur "curl est nécessaire pour télécharger Bascule (ou --binaire)"
		info "Téléchargement de $url/$fichier"
		curl -fsSL --retry 2 -o "$tmp/$fichier" "$url/$fichier" && curl -fsSL --retry 2 -o "$tmp/SHA256SUMS" "$url/SHA256SUMS" ||
			erreur "téléchargement impossible"
		# --ignore-missing seul accepterait une liste où ce fichier manque.
		grep " [ *]\?$fichier\$" "$tmp/SHA256SUMS" > "$tmp/somme" || erreur "$fichier n'est pas dans SHA256SUMS"
		(cd "$tmp" && sha256sum --quiet -c somme) || erreur "le fichier téléchargé est abîmé"
		mv "$tmp/$fichier" "$tmp/bascule"
	fi
	chmod 755 "$tmp/bascule"
	"$tmp/bascule" help > /dev/null 2>&1 || erreur "cet exécutable ne fonctionne pas sur ce serveur"
}

poser_binaire() {
	mkdir -p "$base/bin"
	cp "$tmp/bascule" "$bin.nouveau"
	mv "$bin.nouveau" "$bin" # d'un seul coup, même si Bascule tourne
}

# a_redemarrer <nom> : le service tourne avec un exécutable remplacé depuis.
a_redemarrer() {
	local debut
	debut=$(systemctl show -p ExecMainStartTimestamp --value --timestamp=unix "bascule-$1" 2> /dev/null) || return 1
	debut=${debut#@}
	[[ $debut =~ ^[0-9]+$ ]] && [ "$(stat -c %Z "$bin")" -gt "$debut" ]
}

actif() { systemctl is-active --quiet "bascule-$1" 2> /dev/null; }

# --- Mise à jour ---

if [ "$action" = mise-a-jour ]; then
	[ -x "$bin" ] || erreur "Bascule n'est pas installé dans $base"
	obtenir_binaire
	if cmp -s "$tmp/bascule" "$bin"; then
		info "Cette version est déjà installée"
	else
		cp -p "$bin" "$bin.precedent"
		poser_binaire
		info "Nouvelle version installée ; l'ancienne est gardée dans $bin.precedent"
	fi
	services=''
	for n in $(noms_installes); do
		if actif "$n" && a_redemarrer "$n"; then services="$services bascule-$n"; fi
	done
	if [ -n "$services" ]; then
		cat <<F

Les sites publiés restent en ligne. Pour que l'administration utilise la
nouvelle version :

  sudo systemctl restart$services

Vérifiez ensuite que tout tourne :

  systemctl is-active$services

Pour revenir à l'ancienne version :

  $relancer --mise-a-jour --binaire $bin.precedent
F
	fi
	exit
fi

# --- Désinstallation ---

if [ "$action" = desinstaller ]; then
	[ -n "$nom" ] || { echo "Sites installés : $(noms_installes | tr '\n' ' ')"; demander nom "Site à désinstaller"; }
	verifier_nom
	unite=/etc/systemd/system/bascule-$nom.service
	caddy=/etc/caddy/sites/$nom.caddy
	if [ -e "$unite" ] || [ -e "$caddy" ] || actif "$nom"; then
		echo "Commencez par retirer le service et le bloc Caddy, avec un compte qui a sudo :"
		if [ -e "$caddy" ]; then
			cat <<F

  sudo rm $caddy
  sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
F
		fi
		if [ -e "$unite" ] || actif "$nom"; then
			cat <<F

  sudo systemctl disable --now bascule-$nom
  sudo rm -f $unite
  sudo systemctl daemon-reload
F
		fi
		cat <<F

Puis relancez :

  $relancer --desinstaller --nom $nom

Rien n'a encore été modifié.
F
		exit
	fi
	config=$base/config/$nom
	if [ -f "$config/reglages" ]; then
		for f in reglages "bascule-$nom.service" "$nom.caddy"; do rm -f "$config/$f" "$config/$f.precedent"; done
		rmdir "$config" 2> /dev/null || true
		info "Réglages de $nom retirés"
	else
		info "$nom n'est pas installé dans $base"
	fi
	if [ -z "$(noms_installes)" ] && [ -e "$bin" ]; then
		rm -f "$bin" "$bin.precedent"
		info "Exécutable retiré : aucun autre site ne l'utilise"
	fi
	rmdir "$base/config" "$base/bin" "$base/sites" "$base" 2> /dev/null || true
	if [ -d "$base/sites/$nom" ]; then
		cat <<F

Le site est gardé, avec ses comptes et son historique :

  $base/sites/$nom

Réinstaller sous le même nom le reprendra. Pour le supprimer définitivement,
après l'avoir sauvegardé si besoin :

  rm -r $base/sites/$nom
F
	fi
	exit
fi

# --- Installation ---

# Sans domaine, --nom désigne un site déjà installé.
if [ -z "$nom" ] || [ ! -f "$base/config/$nom/reglages" ]; then
	demander domaine "Nom de domaine du site (comme exemple.org)"
	[ -n "$domaine" ] || { usage >&2; erreur "--domaine est requis"; }
	verifier_domaine
	defaut=${domaine%%.*}
	# Le même domaine reprend le même site, quel que soit le nom choisi alors.
	for n in $(noms_installes); do
		[ "$(reglage "$n" DOMAINE)" != "$domaine" ] || defaut=$n
	done
	if [ -f "$base/config/$defaut/reglages" ] && [ "$(reglage "$defaut" DOMAINE)" = "$domaine" ]; then
		nom=${nom:-$defaut}
	fi
	demander nom "Nom court du site" "$defaut"
fi
verifier_nom

config=$base/config/$nom
racine=$base/sites/$nom
if [ -f "$config/reglages" ]; then
	ancien=$(reglage "$nom" DOMAINE)
	# Un début de domaine commun (www.a.org, www.b.org) ne doit pas changer un
	# site en un autre ; avec --site non plus.
	if [ -n "$domaine" ] && [ "$domaine" != "$ancien" ]; then
		[ -z "$site$modele" ] || erreur "$nom est déjà le site de $ancien : choisissez un autre --nom"
		if [ -t 0 ]; then
			reponse=''
			demander reponse "$nom est le site de $ancien. Lui donner le domaine $domaine ? (oui/non)" non
			[ "$reponse" = oui ] || erreur "choisissez un autre --nom"
		else
			info "$nom passe de $ancien à $domaine"
		fi
	fi
	domaine=${domaine:-$ancien}
	verifier_domaine
	port=${port:-$(reglage "$nom" PORT)}
	www=${www:-$(reglage "$nom" WWW)}
fi
for n in $(noms_installes); do
	[ "$n" = "$nom" ] || [ "$(reglage "$n" DOMAINE)" != "$domaine" ] || erreur "$domaine est déjà le domaine de $n"
	[ "$n" = "$nom" ] || [ "$(reglage "$n" PORT)" != "$port" ] || erreur "le port $port est déjà celui de $n"
done

if [ ! -e "$racine" ]; then
	[ -n "$modele" ] || demander site "Dossier d'un site existant à copier (vide pour un nouveau site)"
	# read ne remplace pas le tilde.
	# shellcheck disable=SC2088
	case $site in "~/"*) site=$HOME/${site#"~/"} ;; esac
	[ -z "$site" ] || [ -z "$modele" ] || erreur "--site et --modele s'excluent"
	[ -z "$site" ] || [ -f "$site/site.toml" ] || erreur "--site : pas de site.toml dans « $site »"
fi
demander www "Rediriger aussi www.$domaine vers $domaine ? (oui/non)" non
case $www in oui|non) ;; *) erreur "répondez par oui ou non" ;; esac

port_pris() {
	local n
	for n in $(noms_installes); do
		if [ "$n" != "$nom" ] && [ "$(reglage "$n" PORT)" = "$1" ]; then return 0; fi
	done
	# Un service arrêté garde son port.
	grep -rqsE -- "--port[= ]$1([^0-9]|\$)" /etc/systemd/system --exclude="bascule-$nom.service" || occupe "$1"
}
if [ -z "$port" ]; then
	port=8090
	while port_pris "$port"; do port=$((port + 1)); done
fi
[[ $port =~ ^[1-9][0-9]{3,4}$ ]] && [ "$port" -ge 1024 ] && [ "$port" -le 65535 ] || erreur "--port : nombre attendu, de 1024 à 65535"
if [ ! -f "$config/reglages" ] || [ "$port" != "$(reglage "$nom" PORT)" ]; then
	! port_pris "$port" || erreur "le port $port est déjà utilisé"
fi

# verifier_site <dossier> : ce que suppose la configuration de Caddy.
verifier_site() {
	local sortie
	sortie=$(grep -E '^[[:space:]]*(build\.)?output_dir[[:space:]]*=' "$1/site.toml" || true)
	[ -z "$sortie" ] || grep -qE "=[[:space:]]*[\"'](\./)?public/?[\"']" <<< "$sortie" ||
		erreur "site.toml : ce script demande output_dir = \"public\""
	! grep -qE "^[[:space:]]*base_url[[:space:]]*=[[:space:]]*[\"']https?://[^/\"']+/[^\"']" "$1/site.toml" ||
		erreur "site.toml : ce script publie à la racine du domaine, retirez le sous-dossier de base_url"
}
if [ -e "$racine" ]; then
	[ -f "$racine/site.toml" ] || erreur "$racine existe, mais ce n'est pas un site (pas de site.toml)"
	verifier_site "$racine"
elif [ -n "$site" ]; then
	verifier_site "$site"
fi

if [ ! -x "$bin" ]; then
	obtenir_binaire
	poser_binaire
	info "Bascule installé : $bin"
elif [ -n "$binaire$version" ]; then
	info "Bascule est déjà installé, sa version est gardée (--mise-a-jour pour la changer)"
fi

if [ -e "$racine" ]; then
	[ -z "$site$modele" ] || info "$racine existe déjà : il est gardé tel quel"
else
	mkdir -p "$base/sites"
	# Le site n'apparaît à sa place qu'une fois complet.
	prepare=$(mktemp -d "$base/sites/.$nom.XXXXXX")
	trap 'rm -rf "$tmp" "$prepare"' EXIT
	if [ -n "$site" ]; then
		"$bin" validate --root "$site" || erreur "le site contient des erreurs : corrigez-les, puis relancez"
		# Ni les comptes ni l'historique d'une autre machine.
		tar -C "$site" --exclude=./public --exclude=./.bascule --exclude=./.git -cf - . | tar -C "$prepare" -xf -
	else
		"$bin" init --template "${modele:-minimal}" "$prepare" > /dev/null
		sed -i "s|^base_url = \"https://example.com\"|base_url = \"https://$domaine\"|" "$prepare/site.toml"
	fi
	"$bin" build --root "$prepare" > /dev/null
	# Caddy traverse le dossier pour lire public/ ; les autres comptes du serveur
	# ne lisent ni les brouillons ni les réglages.
	find "$prepare" -mindepth 1 -maxdepth 1 ! -name public -exec chmod o-rwx {} +
	chmod 711 "$prepare"
	mv -T "$prepare" "$racine"
	info "Site installé : $racine"
fi
if [ ! -f "$racine/public/index.html" ]; then
	"$bin" build --root "$racine"
fi
grep -qE "^[[:space:]]*base_url[[:space:]]*=[[:space:]]*[\"']https://$domaine/?[\"']" "$racine/site.toml" ||
	info "À vérifier : base_url, dans $racine/site.toml, n'est pas https://$domaine"

# ecrire <fichier> : depuis l'entrée ; garde la version précédente si elle change.
ecrire() {
	cat > "$tmp/fichier"
	! cmp -s "$tmp/fichier" "$1" || return 0
	[ ! -e "$1" ] || cp "$1" "$1.precedent"
	cp "$tmp/fichier" "$1"
}
mkdir -p "$config"
unite=$config/bascule-$nom.service
caddy=$config/$nom.caddy

ecrire "$unite" <<F
# Écrit par installer.sh, pour /etc/systemd/system/
[Unit]
Description=Bascule - $domaine
After=network.target

[Service]
User=$(id -un)
Group=$(id -gn)
WorkingDirectory=$racine
ExecStart=$bin serve --port $port
Restart=on-failure
RestartSec=2

# Une photo de 24 Mpx demande environ 200 Mo, le temps de la réduire.
Environment=GOMEMLIMIT=300MiB
MemoryMax=450M

# Bascule ne voit des dossiers personnels que son site et son exécutable, et
# n'écrit que dans le site.
ProtectHome=tmpfs
BindPaths=$racine
BindReadOnlyPaths=$base/bin
ProtectSystem=strict
ReadWritePaths=$racine
PrivateTmp=true
PrivateDevices=true
NoNewPrivileges=true
CapabilityBoundingSet=
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectControlGroups=true
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
RestrictSUIDSGID=true
LockPersonality=true

[Install]
WantedBy=multi-user.target
F

{
	cat <<F
# Écrit par installer.sh, pour /etc/caddy/sites/
$domaine {
	@bascule path /admin /admin/* /api/*
	handle @bascule {
		reverse_proxy localhost:$port
	}
	handle {
		root * $racine/public
		encode zstd gzip
		file_server
	}
	handle_errors {
		@introuvable expression {err.status_code} == 404
		handle @introuvable {
			root * $racine/public
			rewrite * /404.html
			file_server
		}
	}
}
F
	[ "$www" = non ] || printf '\nwww.%s {\n\tredir https://%s{uri} permanent\n}\n' "$domaine" "$domaine"
} | ecrire "$caddy"

printf 'DOMAINE=%s\nPORT=%s\nWWW=%s\n' "$domaine" "$port" "$www" | ecrire "$config/reglages"

# --- Ce qu'il reste à faire ---

unite_etc=/etc/systemd/system/bascule-$nom.service
caddy_etc=/etc/caddy/sites/$nom.caddy
numero=0
etape() {
	[ $numero -gt 0 ] || printf '\n%s\n' "Il reste à faire, avec un compte qui a sudo :"
	numero=$((numero + 1))
	printf '\n%s. %s\n\n' "$numero" "$1"
}

if ! cmp -s "$unite" "$unite_etc"; then
	etape "Installer le service, qui fait tourner l'administration en permanence"
	cat <<F
  sudo install -m 644 $unite $unite_etc
  sudo systemctl daemon-reload
  sudo systemctl enable bascule-$nom
  sudo systemctl restart bascule-$nom

Pour lire ce fichier avant : cat $unite
F
elif ! actif "$nom" || a_redemarrer "$nom"; then
	etape "Démarrer ou redémarrer le service"
	cat <<F
  sudo systemctl enable bascule-$nom
  sudo systemctl restart bascule-$nom

S'il ne démarre pas : sudo journalctl -u bascule-$nom -n 30
F
elif ! occupe "$port"; then
	etape "Comprendre pourquoi l'administration ne répond pas sur le port $port"
	echo "  sudo journalctl -u bascule-$nom -n 30"
fi

# Caddy n'est pas dans le groupe de ce compte : il lui faut le droit de traverser
# chaque dossier jusqu'à public/.
fermes='' d=$racine
while [ "$d" != / ]; do
	[ $((0$(stat -c %a "$d") & 1)) = 1 ] || fermes="$d $fermes"
	d=$(dirname "$d")
done
if [ -n "$fermes" ]; then
	etape "Laisser Caddy atteindre le site"
	cat <<F
  sudo chmod o+x ${fermes% }

Ce droit permet de traverser le dossier, pas d'en voir la liste. Les fichiers
que tout le monde peut lire deviennent accessibles aux autres comptes du
serveur, s'ils en connaissent le chemin.
F
fi

if ! command -v caddy > /dev/null; then
	etape "Installer Caddy, le serveur web"
	echo "  sudo apt update && sudo apt install caddy"
fi
if ! cmp -s "$caddy" "$caddy_etc" || ! grep -qxF 'import sites/*.caddy' /etc/caddy/Caddyfile 2> /dev/null; then
	etape "Ajouter le site à Caddy, qui le publie et s'occupe du certificat HTTPS"
	# Le bloc d'un même domaine, ailleurs, ferait refuser la configuration.
	if grep -rqsE --exclude="$nom.caddy" "^[[:space:]]*(https?://)?${domaine//./\\.}([[:space:],{:]|\$)" /etc/caddy; then
		cat <<F
Attention : $domaine est déjà dans la configuration de Caddy. Retirez d'abord
l'ancien bloc ; pour le trouver : grep -rn $domaine /etc/caddy

F
	fi
	cat <<F
  sudo mkdir -p /etc/caddy/sites
  sudo install -m 644 $caddy $caddy_etc
F
	grep -qxF 'import sites/*.caddy' /etc/caddy/Caddyfile 2> /dev/null ||
		printf '%s\n' "  printf '\nimport sites/*.caddy\n' | sudo tee -a /etc/caddy/Caddyfile"
	cat <<F
  sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy

Le nom de domaine doit déjà pointer vers ce serveur, et les ports 80 et 443
être ouverts. Pour lire ce fichier avant : cat $caddy
F
fi

if [ ! -f "$racine/.bascule/users.json" ]; then
	etape "Créer le premier compte, une fois le service démarré"
	cat <<F
  sudo journalctl -u bascule-$nom -n 20

Le code affiché est à saisir sur https://$domaine/admin/. Il change à chaque
démarrage : seul le dernier compte.
F
fi

echo
if [ $numero = 0 ]; then
	echo "✓ Tout est en place."
else
	echo "Pour vérifier, ou revoir ce qu'il reste à faire : $relancer --nom $nom"
fi
cat <<F

Site             https://$domaine/
Administration   https://$domaine/admin/ (port local $port)
Dossier du site  $racine
F

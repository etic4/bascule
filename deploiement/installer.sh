#!/usr/bin/env bash
# Installe un site Bascule et son administration sur un serveur Debian ou Ubuntu.
set -euo pipefail

usage() {
	cat <<'U'
Usage : installer.sh --serveur root@hote --domaine exemple.org --site dossier [options]

  --serveur       adresse SSH, avec un compte root ou sudo sans mot de passe
  --domaine       nom de domaine, qui pointe déjà vers le serveur
  --site          dossier local du site à envoyer
  --nom           nom court du site (défaut : début du domaine)
  --port          port local de l'administration (défaut : premier libre dès 8090)
  --www           redirige aussi www.<domaine> vers <domaine>
  --binaire       exécutable à envoyer (défaut : compilé depuis ce dépôt)
  --installer-caddy   installe Caddy avec apt s'il manque

Un site déjà installé n'est jamais écrasé. Pour changer de version de Bascule :

  installer.sh --serveur root@hote --mise-a-jour [--binaire fichier]
U
}
erreur() { echo "Erreur : $*" >&2; exit 1; }

serveur= domaine= site= nom= port= www= binaire= caddy= maj=
while [ $# -gt 0 ]; do
	case $1 in
		--serveur|--domaine|--site|--nom|--port|--binaire)
			[ $# -ge 2 ] || erreur "$1 demande une valeur"
			printf -v "${1#--}" %s "$2"; shift ;;
		--www) www=oui ;;
		--installer-caddy) caddy=oui ;;
		--mise-a-jour) maj=oui ;;
		-h|--help) usage; exit ;;
		*) usage >&2; erreur "option inconnue : $1" ;;
	esac
	shift
done

# Ces valeurs sont recopiées dans des fichiers de configuration : rien d'autre
# que des lettres, chiffres, points et tirets.
[[ $serveur =~ ^[A-Za-z0-9_][A-Za-z0-9_.@:-]*$ ]] || erreur "--serveur est requis"
if [ -z "$maj" ]; then
	[[ $domaine =~ ^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$ ]] || erreur "--domaine : nom attendu, comme exemple.org"
	nom=${nom:-${domaine%%.*}}
	[[ $nom =~ ^[a-z][a-z0-9-]{0,22}$ ]] || erreur "--nom : 23 lettres minuscules, chiffres ou tirets au plus"
	[[ -z $port || $port =~ ^[1-9][0-9]{3,4}$ ]] || erreur "--port : nombre attendu, à partir de 1000"
	[ -f "$site/site.toml" ] || erreur "--site : pas de site.toml dans « $site »"
	# Caddy sert public/ à la racine du domaine.
	! grep -E '^[[:space:]]*(build\.)?output_dir[[:space:]]*=' "$site/site.toml" | grep -qvE "=[[:space:]]*[\"'](\./)?public/?[\"']" ||
		erreur "site.toml : ce script demande output_dir = \"public\""
	! grep -qE "^[[:space:]]*base_url[[:space:]]*=[[:space:]]*[\"']https?://[^/\"']+/[^\"']" "$site/site.toml" ||
		erreur "site.toml : ce script publie à la racine du domaine, retirez le sous-dossier de base_url"
fi

ici=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

case $(ssh "$serveur" uname -m) in
	x86_64) arch=amd64 ;;
	aarch64) arch=arm64 ;;
	*) erreur "architecture du serveur non prise en charge" ;;
esac
mkdir "$tmp/envoi"
if [ -n "$binaire" ]; then
	cp "$binaire" "$tmp/envoi/bascule"
else
	echo "→ Compilation pour linux/$arch"
	# Sans CGO, l'exécutable ne dépend pas de la libc du serveur.
	(cd "$ici/../bascule" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -o "$tmp/envoi/bascule" ./cmd/bascule)
fi
if [ -z "$maj" ]; then
	cp "$ici/bascule@.service" "$ici/site.caddy" "$tmp/envoi/"
	mkdir "$tmp/envoi/site"
	# Ni les comptes ni l'historique locaux ne partent sur le serveur.
	tar -C "$site" --exclude=./public --exclude=./.bascule --exclude=./.git -cf - . | tar -C "$tmp/envoi/site" -xf -
fi

cat > "$tmp/envoi/distant.sh" <<'D'
set -euo pipefail
umask 022 # Caddy doit pouvoir lire public/
nom=$1 domaine=$2 port=$3 www=$4 caddy=$5 maj=$6
envoi=$(cd "$(dirname "$0")" && pwd)
erreur() { echo "Erreur : $*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || erreur "il faut être root sur le serveur"
bin=/usr/local/bin/bascule

# systemd dit « active » d'un programme qui s'arrête et redémarre sans cesse :
# seul le port montre que Bascule fonctionne.
repond() {
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		sleep 1
		(exec 3<> "/dev/tcp/127.0.0.1/$1") 2> /dev/null && return
	done
	return 1
}

if [ "$maj" = oui ]; then
	[ -x "$bin" ] || erreur "Bascule n'est pas installé sur ce serveur"
	if cmp -s "$envoi/bascule" "$bin"; then
		echo "  Cette version est déjà installée"
		exit
	fi
	# Un site arrêté avant la mise à jour le reste, et ne la fait pas échouer.
	sites=
	for f in /etc/bascule/*.env; do
		n=$(basename "$f" .env)
		if systemctl is-active --quiet "bascule@$n"; then sites="$sites $n"; else echo "  bascule@$n est arrêté : pas redémarré"; fi
	done
	cp "$bin" "$bin.precedent"
	install -m 755 "$envoi/bascule" "$bin.nouveau" && mv "$bin.nouveau" "$bin"
	for n in $sites; do
		systemctl restart "bascule@$n" || true
		if ! repond "$(sed -n 's/^PORT=//p' "/etc/bascule/$n.env")"; then
			journalctl -u "bascule@$n" -n 10 --no-pager >&2
			mv "$bin.precedent" "$bin"
			for m in $sites; do
				systemctl reset-failed "bascule@$m" || true
				systemctl restart "bascule@$m" || true
			done
			erreur "bascule@$n ne démarre pas avec cette version : l'ancienne est remise en place"
		fi
		echo "  bascule@$n redémarré"
	done
	exit
fi

racine=/srv/bascule/$nom
[ ! -e "$racine" ] || erreur "$racine existe déjà : ce site est installé, rien n'a été modifié"
if ! command -v caddy > /dev/null; then
	[ "$caddy" = oui ] || erreur "Caddy n'est pas installé (option --installer-caddy)"
	apt-get update -q && apt-get install -yq caddy
fi
caddyfile=/etc/caddy/Caddyfile
! grep -rqsE "^[[:space:]]*(https?://)?${domaine//./\\.}([[:space:],{:]|$)" /etc/caddy || erreur "$domaine est déjà dans la configuration de Caddy"
if [ -z "$port" ]; then
	port=8090
	while grep -qsx "PORT=$port" /etc/bascule/*.env || (exec 3<> "/dev/tcp/127.0.0.1/$port") 2> /dev/null; do port=$((port + 1)); done
fi

if [ ! -x "$bin" ]; then
	install -m 755 "$envoi/bascule" "$bin"
elif ! cmp -s "$envoi/bascule" "$bin"; then
	echo "  Bascule est déjà installé et sert d'autres sites : sa version est gardée (--mise-a-jour pour la changer)"
fi
"$bin" validate --root "$envoi/site" || erreur "le site contient des erreurs : rien n'a été installé"

user=bascule-$nom
id "$user" > /dev/null 2>&1 || useradd --system --user-group --home-dir "$racine" --shell /usr/sbin/nologin "$user"
# Un échec à partir d'ici laisse des fichiers, que seul un humain doit effacer.
trap '[ $? = 0 ] || cat >&2 <<F

Installation incomplète. Pour tout retirer avant de recommencer :
  systemctl disable --now bascule@$nom
  rm -rf $racine /etc/bascule/$nom.env /etc/caddy/sites/$nom.caddy
  userdel $user
F' EXIT
install -d -m 755 /srv/bascule /etc/bascule
cp -r "$envoi/site" "$racine"
chown -R "$user:$user" "$racine"
# Caddy lit public/ ; les autres sites n'entrent pas ici (brouillons, comptes).
chown "$user:caddy" "$racine"
chmod 750 "$racine"
setpriv --reuid "$user" --regid "$user" --clear-groups "$bin" build --root "$racine"
[ -f "$racine/public/index.html" ] || erreur "le site n'a pas été construit dans public/ : voir output_dir dans site.toml"

echo "PORT=$port" > "/etc/bascule/$nom.env"
install -m 644 "$envoi/bascule@.service" /etc/systemd/system/bascule@.service
systemctl daemon-reload
systemctl enable --now "bascule@$nom"

mkdir -p /etc/caddy/sites
conf=/etc/caddy/sites/$nom.caddy
sed "s/@DOMAINE@/$domaine/; s/@NOM@/$nom/; s/@PORT@/$port/; /^#/d" "$envoi/site.caddy" > "$conf"
if [ "$www" = oui ]; then
	printf '\nwww.%s {\n\tredir https://%s{uri} permanent\n}\n' "$domaine" "$domaine" >> "$conf"
fi
cp "$caddyfile" "$envoi/Caddyfile.avant"
grep -qxF 'import sites/*.caddy' "$caddyfile" || printf '\nimport sites/*.caddy\n' >> "$caddyfile"
if ! caddy validate --config "$caddyfile" --adapter caddyfile > "$envoi/caddy.log" 2>&1; then
	cat "$envoi/caddy.log" >&2
	rm "$conf"; cp "$envoi/Caddyfile.avant" "$caddyfile"
	erreur "configuration de Caddy refusée, remise comme avant. Le site est dans $racine"
fi
systemctl reload caddy

repond "$port" || { journalctl -u "bascule@$nom" -n 20 --no-pager; erreur "bascule@$nom ne démarre pas"; }
echo
echo "Site            https://$domaine/"
echo "Administration  https://$domaine/admin/ (port local $port)"
echo "Premier compte, code affiché par Bascule :"
# Le journal garde les codes des démarrages précédents : seul le dernier compte.
journalctl _SYSTEMD_INVOCATION_ID="$(systemctl show -p InvocationID --value "bascule@$nom")" --no-pager -o cat
D

echo "→ Envoi vers $serveur"
tar -C "$tmp/envoi" -czf "$tmp/envoi.tgz" .
distant=$(ssh "$serveur" mktemp -d)
[[ $distant =~ ^/[A-Za-z0-9/._-]+$ ]] || erreur "dossier temporaire inattendu sur le serveur"
ssh "$serveur" "tar --no-overwrite-dir -xzf - -C $distant" < "$tmp/envoi.tgz"
echo "→ Installation"
code=0
ssh "$serveur" "s=; [ \$(id -u) = 0 ] || s=sudo; \$s bash $distant/distant.sh '$nom' '$domaine' '$port' '$www' '$caddy' '$maj'; c=\$?; \$s rm -rf $distant; exit \$c" || code=$?
[ $code = 0 ] || exit $code
echo "✓ Terminé"

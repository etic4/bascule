// Préférences du navigateur, gardées dans des cookies pour que le serveur les
// applique aux pages qu'il génère.

const ONE_YEAR = 365 * 24 * 60 * 60;

export function getCookie(name) {
  const found = document.cookie.split('; ').find((c) => c.startsWith(`${name}=`));
  return found ? decodeURIComponent(found.slice(name.length + 1)) : null;
}

export function setCookie(name, value) {
  document.cookie = `${name}=${encodeURIComponent(value)}; path=/; max-age=${ONE_YEAR}; samesite=lax`;
}

export function removeCookie(name) {
  document.cookie = `${name}=; path=/; max-age=0`;
}

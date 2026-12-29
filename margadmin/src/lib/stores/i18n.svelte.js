import { locales, availableLocales } from '../i18n/index.js';

let locale = $state('fr');

export function t(key, params) {
  let str = locales[locale]?.[key] ?? locales['fr'][key] ?? key;
  if (params) {
    for (const [k, v] of Object.entries(params))
      str = str.replaceAll(`{${k}}`, String(v));
  }
  return str;
}

export function fieldLabel(name) {
  return locales[locale]?.fields?.[name] ?? locales['fr']?.fields?.[name] ?? name;
}

export function setLocale(lang) {
  locale = lang;
  localStorage.setItem('margadmin-locale', lang);
  document.documentElement.lang = lang;
}

export function getLocale() { return locale; }

export function initLocale() {
  const saved = localStorage.getItem('margadmin-locale');
  if (saved && locales[saved]) {
    locale = saved;
    document.documentElement.lang = saved;
  }
}

export { availableLocales };

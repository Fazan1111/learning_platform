export function safeAuthReturn(value: unknown, locale: string): string {
  const fallback = `/${['en', 'km', 'ms', 'ar'].includes(locale) ? locale : 'en'}`;
  if (typeof value !== 'string' || value.length > 1024 || !value.startsWith('/') || value.startsWith('//')) {
    return fallback;
  }
  if (
    [...value].some(
      (character) => character === '\\' || character.charCodeAt(0) <= 32 || character.charCodeAt(0) === 127,
    )
  ) {
    return fallback;
  }
  try {
    const url = new URL(value, 'https://local.invalid');
    if (url.origin !== 'https://local.invalid' || /%(?:2f|5c|00|0[ad])/i.test(url.pathname)) {
      return fallback;
    }
    if (url.pathname !== fallback && !url.pathname.startsWith(`${fallback}/`)) {
      return fallback;
    }
    if (/\/(login|register|verify-email|reset-password|forgot-password)\/?$/.test(url.pathname)) {
      return fallback;
    }
    return url.pathname + url.search + url.hash;
  } catch {
    return fallback;
  }
}

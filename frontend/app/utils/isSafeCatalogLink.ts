export function isSafeCatalogLink(value: string): boolean {
  if (!value.startsWith('https://') || /[\\\s]/.test(value)) {
    return false;
  }
  try {
    const url = new URL(value);
    return url.protocol === 'https:' && url.hostname !== '' && !url.username && !url.password;
  } catch {
    return false;
  }
}

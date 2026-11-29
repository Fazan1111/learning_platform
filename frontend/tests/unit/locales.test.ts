import { expect, test } from 'vitest';

import ar from '../../i18n/locales/ar.json';
import en from '../../i18n/locales/en.json';
import km from '../../i18n/locales/km.json';
import ms from '../../i18n/locales/ms.json';

for (const [locale, dictionary] of Object.entries({ ar, km, ms })) {
  test(`${locale} translates every English shell string`, () => {
    expect(Object.keys(dictionary).sort()).toEqual(Object.keys(en).sort());

    for (const section of ['home', 'nav', 'catalog', 'auth', 'learning'] as const) {
      expect(Object.keys(dictionary[section]).sort()).toEqual(Object.keys(en[section]).sort());
      expect(Object.values(dictionary[section]).every((value) => value.trim().length > 0)).toBe(true);
    }
  });
}

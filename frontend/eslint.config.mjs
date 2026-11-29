import { importX } from 'eslint-plugin-import-x';

import withNuxt from './.nuxt/eslint.config.mjs';

export default withNuxt(
  {
    plugins: { 'import-x': importX },
    rules: {
      'max-len': ['error', { code: 120 }],
      quotes: ['error', 'single', { avoidEscape: true }],
      semi: ['error', 'always'],
      'vue/html-self-closing': [
        'error',
        { html: { void: 'always', normal: 'always', component: 'always' }, svg: 'always', math: 'always' },
      ],
      'import-x/order': [
        'error',
        {
          groups: [['builtin', 'external'], 'internal', ['parent', 'sibling', 'index']],
          pathGroups: [{ pattern: '{~,~~,@,@@}/**', group: 'internal' }],
          pathGroupsExcludedImportTypes: ['builtin'],
          alphabetize: { order: 'asc', caseInsensitive: true },
          'newlines-between': 'always',
        },
      ],
    },
  },
  {
    files: ['**/*.{ts,vue}'],
    rules: {
      '@typescript-eslint/consistent-type-imports': 'error',
    },
  },
);

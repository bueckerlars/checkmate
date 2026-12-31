import js from '@eslint/js'
import prettier from 'eslint-config-prettier'
import vue from 'eslint-plugin-vue'
import globals from 'globals'
import ts from 'typescript-eslint'

/** Limits what the files of a layer may import. */
function layer(files, forbidden, message) {
  return {
    files,
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            { group: ['../*'], message: 'Use the @/ alias, so the layer rules can see the import.' },
            { group: ['@/router', '@/main', '@/App.vue', ...forbidden], message },
          ],
        },
      ],
    },
  }
}

export default ts.config(
  { ignores: ['dist', 'src/components/ui', 'playwright-report', 'test-results'] },
  js.configs.recommended,
  ts.configs.recommended,
  vue.configs['flat/recommended'],
  prettier,
  {
    languageOptions: { globals: { ...globals.browser, ...globals.node }, parserOptions: { parser: ts.parser } },
    rules: { 'vue/multi-word-component-names': 'off' },
  },

  // The architecture: features → components → lib → locales. The features do not know each other.
  layer(['src/locales/**'], ['@/*'], 'Locales are plain texts and import nothing.'),
  layer(['src/lib/**'], ['@/features/*', '@/components/*'], 'lib must not know the user interface.'),
  layer(['src/components/**'], ['@/features/*', '@/lib/api'], 'Shared components know neither features nor the API.'),
  layer(['src/features/play/**'], ['@/features/account/*'], 'play must not depend on other features.'),
  layer(['src/features/account/**'], ['@/features/play/*'], 'account must not depend on other features.'),
)

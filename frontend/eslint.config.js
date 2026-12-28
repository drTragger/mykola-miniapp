import js from '@eslint/js'
import prettier from 'eslint-config-prettier'
import vue from 'eslint-plugin-vue'
import globals from 'globals'

export default [
  js.configs.recommended,
  ...vue.configs['flat/recommended'],
  prettier,
  {
    files: ['src/**', 'tests/**'],
    languageOptions: { globals: globals.browser },
    rules: { 'vue/multi-word-component-names': ['error', { ignores: ['App', 'Root'] }] }
  },
  {
    files: ['public/sw.js'],
    languageOptions: { globals: globals.serviceworker }
  },
  {
    files: ['public/telegram.js'],
    languageOptions: { globals: globals.browser, sourceType: 'script' }
  },
  {
    files: ['*.cjs'],
    languageOptions: { globals: globals.node, sourceType: 'commonjs' }
  },
  {
    files: ['*.config.js'],
    languageOptions: { globals: globals.node }
  }
]

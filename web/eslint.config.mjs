// ESLint 9 flat config. The rule set is the one of the former .eslintrc.js: airbnb-base 15 (through
// @vue/eslint-config-airbnb), eslint-plugin-import recommended, eslint-plugin-vue `essential`
// (Vue 3), eslint-plugin-vuejs-accessibility recommended and the Vuetify 4 rules of
// eslint-plugin-vuetify, plus the project rules below.
import { createRequire } from 'node:module';
import { builtinRules } from 'eslint/use-at-your-own-risk';
import globals from 'globals';
import importPlugin from 'eslint-plugin-import';
import pluginVue from 'eslint-plugin-vue';
import pluginVueA11y from 'eslint-plugin-vuejs-accessibility';
import pluginVuetify from 'eslint-plugin-vuetify';

const require = createRequire(import.meta.url);

// airbnb-base ships eslintrc files only; its rules are taken as they are. Rules that ESLint 9
// no longer has are dropped.
const airbnbRules = Object.assign({}, ...[
  require('eslint-config-airbnb-base/rules/best-practices'),
  require('eslint-config-airbnb-base/rules/errors'),
  require('eslint-config-airbnb-base/rules/node'),
  require('eslint-config-airbnb-base/rules/style'),
  require('eslint-config-airbnb-base/rules/variables'),
  require('eslint-config-airbnb-base/rules/es6'),
  require('eslint-config-airbnb-base/rules/imports'),
  require('eslint-config-airbnb-base/rules/strict'),
].map((config) => config.rules));

Object.keys(airbnbRules).forEach((rule) => {
  if (!rule.includes('/') && !builtinRules.has(rule)) {
    delete airbnbRules[rule];
  }
});

export default [
  {
    ignores: ['public/**', 'node_modules/**', 'storybook-static/**'],
  },

  // Sets ecmaVersion 2018: the language options below come after it.
  importPlugin.flatConfigs.recommended,

  {
    files: ['**/*.{js,mjs,cjs,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: {
        ...globals.browser,
        ...globals.node,
      },
    },
    linterOptions: {
      // ESLint 7 did not report unused disable directives.
      reportUnusedDisableDirectives: 'off',
    },
  },

  {
    rules: airbnbRules,
  },

  ...pluginVue.configs['flat/essential'],
  ...pluginVueA11y.configs['flat/recommended'],

  {
    settings: {
      'import/resolver': {
        node: {
          extensions: ['.js', '.vue', '.json'],
        },
        alias: {
          map: [['@', './src']],
          extensions: ['.vue', '.js'],
        },
      },
      'import/extensions': ['.js', '.jsx', '.mjs', '.ts', '.tsx'],
      'import/core-modules': [],
      'import/ignore': ['node_modules', '\\.(coffee|scss|css|less|hbs|svg|json)$'],
    },
    rules: {
      // @vue/eslint-config-airbnb
      'import/extensions': ['error', 'always', {
        js: 'never',
        mjs: 'never',
        jsx: 'never',
        ts: 'never',
        tsx: 'never',
      }],
      'vuejs-accessibility/no-onchange': 'off',
      'no-param-reassign': ['error', {
        props: true,
        ignorePropertyModificationsFor: ['state', 'acc', 'e'],
      }],

      // Defaults that changed in ESLint 9, set back to those of ESLint 7.
      'no-unused-vars': ['error', {
        vars: 'all', args: 'after-used', ignoreRestSiblings: true, caughtErrors: 'none',
      }],
      'no-constant-condition': ['warn', { checkLoops: true }],
      'no-inner-declarations': ['error', 'functions', { blockScopedFunctions: 'disallow' }],
      'no-useless-computed-key': ['error', { enforceForClassMembers: false }],

      // The project
      'no-bitwise': 'off',
      'no-console': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
      'no-debugger': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
      'linebreak-style': 'off',
      'prefer-destructuring': 'off',
      'vuejs-accessibility/click-events-have-key-events': 'off',
      'vuejs-accessibility/no-autofocus': 'off',
      // Added to the recommended set in eslint-plugin-vuejs-accessibility 2; not in the 1.x set.
      'vuejs-accessibility/no-static-element-interactions': 'off',
      'vue/valid-v-slot': 'off',
      'vue/multi-word-component-names': 'off',
      // Vue 3 removed these Vue 2 APIs: keep them out of the code.
      'vue/no-deprecated-events-api': 'error',
      'vue/no-deprecated-filter': 'error',
      'vue/no-deprecated-v-on-native-modifier': 'error',
      'vue/require-explicit-emits': 'error',
    },
  },

  {
    // Vuetify 4: the rules of the preset `recommended-v4` of eslint-plugin-vuetify (MD3
    // typography classes, grid props, elevation 0-5, snackbar props). The preset itself also
    // carries the Vuetify 2 -> 3 rules, which report valid Vuetify 3 code (`text` of v-btn).
    files: ['src/**/*.vue'],
    plugins: { vuetify: pluginVuetify },
    rules: {
      ...pluginVuetify.configs['recommended-v4'].rules,
    },
  },

  {
    files: ['tests/unit/**/*.spec.js'],
    languageOptions: {
      globals: {
        ...globals.mocha,
        ...globals.vitest,
      },
    },
  },

  {
    // Build tooling: dependencies of the build only.
    files: ['vite.config.mjs', 'eslint.config.mjs', 'vite/**/*.mjs', '.storybook/*.js'],
    rules: {
      'import/no-extraneous-dependencies': ['error', { devDependencies: true }],
    },
  },

  {
    // Modules Node loads itself (the Vite config and what it imports) and their tests: Node
    // resolves a relative import only with its extension.
    files: ['vite.config.mjs', 'vite/**/*.mjs', 'tests/unit/help-docs.spec.js'],
    rules: {
      'import/extensions': ['error', 'ignorePackages'],
    },
  },
];

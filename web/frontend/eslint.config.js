import js from '@eslint/js';
import react from 'eslint-plugin-react';
import reactHooks from 'eslint-plugin-react-hooks';
import globals from 'globals';

export default [
    {
        ignores: ['dist/**', 'playwright-report/**', 'test-results/**', '../static/app/**']
    },
    js.configs.recommended,
    {
        files: ['**/*.{js,jsx,mjs}'],
        languageOptions: {
            ecmaVersion: 'latest',
            sourceType: 'module',
            globals: { ...globals.browser },
            parserOptions: { ecmaFeatures: { jsx: true } }
        },
        plugins: { react, 'react-hooks': reactHooks },
        settings: { react: { version: 'detect' } },
        rules: {
            ...react.configs.recommended.rules,
            // Keep the two long-standing hook rules. The React Compiler-era
            // rules from the v7 recommended preset flag intentional patterns
            // across this codebase and are adopted incrementally instead.
            'react-hooks/rules-of-hooks': 'error',
            'react-hooks/exhaustive-deps': 'warn',
            // React 19 + the automatic JSX runtime do not need React in scope.
            'react/react-in-jsx-scope': 'off',
            // The codebase is plain JS without runtime prop validation.
            'react/prop-types': 'off',
            'no-unused-vars': ['error', { argsIgnorePattern: '^_', varsIgnorePattern: '^_', caughtErrors: 'none' }]
        }
    },
    {
        files: ['tests/**/*.{js,mjs}', '*.config.js'],
        languageOptions: { globals: { ...globals.node } }
    }
];

# Mechanical Design & Accessibility Enforcement

> **Applies when:** Configuring CSS, Tailwind, ESLint, Stylelint, or Biome to mechanically enforce UI and accessibility standards.
> **Keywords:** stylelint, eslint, jsx-a11y, tailwindcss, biome, lint:design, raw hex, arbitrary values, pre-commit.

Use these linter configurations to mechanically enforce [`designs/design-system.md`](../designs/design-system.md) rules so AI agents cannot introduce hardcoded hex colors, arbitrary pixel values, broken keyboard accessibility, or conflicting Tailwind utilities.

**Pick one stack per project:** Use **either** Stylelint + ESLint (Sections 1 & 2) **or** Biome (Section 3)—do not enable overlapping CSS/JS linters simultaneously.

---

## 1. Stylelint: Enforce Design Tokens & Block Arbitrary CSS Values
Use [stylelint-declaration-strict-value](https://www.npmjs.com/package/stylelint-declaration-strict-value) to force CSS properties (colors, spacing, font sizes, radii, z-index) to reference CSS custom properties (`var(--...)`) rather than raw values.

### Install
```bash
npm install -D stylelint stylelint-config-standard stylelint-declaration-strict-value
```

### `stylelint.config.mjs`
```js
/** @type {import('stylelint').Config} */
export default {
  extends: ["stylelint-config-standard"],
  plugins: ["stylelint-declaration-strict-value"],
  rules: {
    // Allow Tailwind v4 CSS directives without false positives
    "at-rule-no-unknown": [
      true,
      {
        ignoreAtRules: ["theme", "source", "utility", "variant", "custom-variant", "apply", "reference"]
      }
    ],
    // Disallow !important and raw hex codes outside token definitions
    "declaration-no-important": true,
    "color-no-hex": true,

    // Force CSS variables for tokens across colors, spacing, typography, radii, and layers
    "scale-unlimited/declaration-strict-value": [
      [
        "/color$/",
        "fill",
        "stroke",
        "font-size",
        "font-family",
        "border-radius",
        "z-index",
        "/^(margin|padding|gap)/"
      ],
      {
        expandShorthand: true,
        ignoreValues: [
          "currentColor",
          "transparent",
          "inherit",
          "initial",
          "unset",
          "none",
          "auto",
          "0"
        ]
      }
    ]
  },
  overrides: [
    {
      // Allow raw hex values strictly inside your design token definition file
      files: ["**/tokens.css", "**/globals.css"],
      rules: {
        "color-no-hex": null
      }
    }
  ]
};
```

---

## 2. ESLint (Flat Config): Accessibility (`jsx-a11y`) & Tailwind CSS v4
Enforce WCAG keyboard/ARIA rules via [eslint-plugin-jsx-a11y](https://www.npmjs.com/package/eslint-plugin-jsx-a11y) and block arbitrary Tailwind values (`p-[13px]`, `bg-[#123456]`) via [eslint-plugin-tailwindcss](https://www.npmjs.com/package/eslint-plugin-tailwindcss) (v4+).

### Install
```bash
npm install -D eslint eslint-plugin-jsx-a11y eslint-plugin-tailwindcss
```

### `eslint.config.mjs` (UI & Accessibility Rules Block)
```js
import jsxA11y from "eslint-plugin-jsx-a11y";
import tailwindcss from "eslint-plugin-tailwindcss";

export default [
  // 1. Accessibility guardrails (labels, roles, keyboard handlers, alt text)
  {
    files: ["**/*.{js,jsx,ts,tsx}"],
    ...jsxA11y.flatConfigs.strict,
    rules: {
      ...jsxA11y.flatConfigs.strict.rules,
      "jsx-a11y/anchor-is-valid": "error",
      "jsx-a11y/click-events-have-key-events": "error",
      "jsx-a11y/no-static-element-interactions": "error",
      "jsx-a11y/label-has-associated-control": "error"
    }
  },

  // 2. Tailwind CSS v4 guardrails (sorting, no arbitrary values, no conflicts)
  ...tailwindcss.configs["flat/recommended"],
  {
    settings: {
      tailwindcss: {
        // Point to your main Tailwind v4 CSS file containing @import "tailwindcss"
        cssConfigPath: "./src/app/globals.css",
        callees: ["cn", "clsx", "cva", "twMerge"]
      }
    },
    rules: {
      "tailwindcss/classnames-order": "error",
      "tailwindcss/no-contradicting-classname": "error",
      // Blocks arbitrary values like text-[13px] or bg-[#fafafa] to enforce your scale
      "tailwindcss/no-arbitrary-value": [
        "error",
        {
          // Allow layout-specific CSS variables or grid templates if needed
          whitelist: ["grid-cols-\\[.*\\]", "grid-rows-\\[.*\\]"]
        }
      ]
    }
  }
];
```

---

## 3. Biome Alternative (Fast All-in-One Rust Linter)
If you use [Biome](https://biomejs.dev/) (v2+) instead of ESLint + Stylelint, enable its built-in accessibility rules and Tailwind v4 rules. Verify exact `nursery` rule availability against your installed Biome version by running `npx biome check .` after creating the config.

### `biome.jsonc`
```jsonc
{
  "$schema": "https://biomejs.dev/schemas/2.0.0/schema.json",
  "css": {
    "parser": {
      "tailwindDirectives": true
    }
  },
  "linter": {
    "enabled": true,
    "rules": {
      "recommended": true,
      "a11y": {
        "recommended": true,
        "useButtonType": "error",
        "useKeyWithClickEvents": "error",
        "noSvgWithoutTitle": "error",
        "useSemanticElements": "error"
      },
      "nursery": {
        "useTailwindSortedClasses": {
          "level": "error",
          "fix": "safe",
          "options": {
            "stylesheet": "./src/app/globals.css",
            "functions": ["cn", "clsx", "cva"]
          }
        },
        "noTailwindRawColors": "error"
      }
    }
  }
}
```

---

## 4. Agent Wiring, Pre-Commit & CI Scripts
Wire checks into `package.json` and CI so neither humans nor agents can bypass design linting:

```json
{
  "scripts": {
    "lint:design": "stylelint \"src/**/*.css\" && eslint \"src/**/*.{ts,tsx}\""
  }
}
```

Or with Biome:
```json
{
  "scripts": {
    "lint:design": "biome check src"
  }
}
```

Run `npm run lint:design` in CI pull-request checks and optionally via `lint-staged` on staged `.css`, `.ts`, and `.tsx` files before commits.

# Curated Color Palettes (WCAG-Verified Tokens)

> **Applies when:** Starting a UI without existing brand colors or choosing a palette that avoids flat white-on-white defaults and random AI colors.
> **Keywords:** color palette, examples, tokens, CSS variables, background, contrast, dark mode, theme, surface.

Pick **one** palette below that matches the product's tone. Place raw hex values inside your CSS token file (`:root` or Tailwind `@theme`) and reference semantic variables (`var(--bg)`, `var(--surface)`, `var(--ink)`) in components per [`designs/design-system.md`](../design-system.md) and [`rules/design-linting.md`](../../rules/design-linting.md).

Every palette uses a **3-tier surface ladder** (`--bg` -> `--bg-subtle` -> `--surface`) plus `--border` (structural hairlines) and `--border-control` (>= 3:1 input/control outlines) so layouts have natural depth without heavy shadows or gradients.

---

## 1. Warm Paper & Terracotta *(Editorial, Notes, Creative Tools, Personal Sites)*
- **Vibe:** Human, calm, warm paper feel—never cold or sterile.
- **Verified contrast:** `--ink` on `--bg` **16.5:1**, `--ink-muted` on `--bg-subtle` **6.6:1**, `--accent` on `--bg` **4.9:1**, `--accent-ink` on `--accent` **5.19:1**, `--border-control` on `--surface` **3.69:1**.

```css
:root {
  --bg: #FAF8F5;
  --bg-subtle: #F2EEE8;
  --surface: #FFFFFF;
  --border: #E4DDD3;
  --border-control: #8C8479;
  --ink: #1C1917;
  --ink-muted: #57534E;
  --accent: #B84A27;
  --accent-ink: #FFFFFF;
  --accent-soft: #F7E6DF;
}
```

---

## 2. Cool Slate & Cobalt *(Developer Tools, Analytics, Technical SaaS)*
- **Vibe:** Crisp, high-clarity technical workspace with clean blue focus.
- **Verified contrast:** `--ink` on `--bg` **16.78:1**, `--ink-muted` on `--bg-subtle` **6.62:1**, `--accent` on `--bg` **6.30:1**, `--accent-ink` on `--accent` **6.70:1**, `--border-control` on `--surface` **3.38:1**.

```css
:root {
  --bg: #F6F8FB;
  --bg-subtle: #EBF0F7;
  --surface: #FFFFFF;
  --border: #D7E0EC;
  --border-control: #7E8DA2;
  --ink: #0F172A;
  --ink-muted: #475569;
  --accent: #1D4ED8;
  --accent-ink: #FFFFFF;
  --accent-soft: #E4ECFD;
}
```

---

## 3. Sage Linen & Forest *(Finance, Health, Calm Productivity)*
- **Vibe:** Grounded, trustworthy, easy on the eyes during long sessions.
- **Verified contrast:** `--ink` on `--bg` **15.32:1**, `--ink-muted` on `--bg-subtle` **6.38:1**, `--accent` on `--bg` **5.66:1**, `--accent-ink` on `--accent` **6.09:1**, `--border-control` on `--surface` **3.53:1**.

```css
:root {
  --bg: #F6F7F4;
  --bg-subtle: #EAECE6;
  --surface: #FFFFFF;
  --border: #D5D9CE;
  --border-control: #828B7E;
  --ink: #1A2118;
  --ink-muted: #4C5749;
  --accent: #1F6F50;
  --accent-ink: #FFFFFF;
  --accent-soft: #E0EFE8;
}
```

---

## 4. Sandstone & Deep Navy *(B2B Operations, Legal, Fintech, Admin)*
- **Vibe:** Authoritative, structured, understated institutional trust.
- **Verified contrast:** `--ink` on `--bg` **16.09:1**, `--ink-muted` on `--bg-subtle` **6.38:1**, `--accent` on `--bg` **10.74:1**, `--accent-ink` on `--accent` **11.50:1**, `--border-control` on `--surface` **3.47:1**.

```css
:root {
  --bg: #F8F7F4;
  --bg-subtle: #EEECE6;
  --surface: #FFFFFF;
  --border: #DDD9CF;
  --border-control: #858A94;
  --ink: #141B29;
  --ink-muted: #4B5565;
  --accent: #1E3A5F;
  --accent-ink: #FFFFFF;
  --accent-soft: #E3EAF2;
}
```

---

## 5. Graphite & Amber *(Dark Mode — Only When Requested or Supported)*
- **Vibe:** Warm dark charcoal surfaces with high-contrast amber primary actions—avoids harsh `#000000` and neon cyberpunk clichés.
- **Verified contrast:** `--ink` on `--bg` **16.61:1**, `--ink-muted` on `--bg-subtle` **6.58:1**, `--accent` on `--bg` **8.50:1**, `--accent-ink` on `--accent` **8.50:1**, `--border-control` on `--surface` **3.40:1**.

```css
:root {
  --bg: #141518;
  --bg-subtle: #1B1D22;
  --surface: #21242B;
  --border: #323642;
  --border-control: #6E7685;
  --ink: #F4F4F5;
  --ink-muted: #A1A1AA;
  --accent: #F59E0B;
  --accent-ink: #141518;
  --accent-soft: #332815;
}
```

---

## Status Colors (Add Only for Real Status Meaning)
Pair status colors with an icon or text label—never rely on color alone:
- **Light themes:** `--status-success: #166534` (soft bg `#DCFCE7`), `--status-warn: #9A3412` (soft bg `#FFEDD5`), `--status-error: #B91C1C` (soft bg `#FEE2E2`).
- **Dark theme:** `--status-success: #4ADE80` (soft bg `#143322`), `--status-warn: #FBBF24` (soft bg `#362811`), `--status-error: #F87171` (soft bg `#3B181B`).

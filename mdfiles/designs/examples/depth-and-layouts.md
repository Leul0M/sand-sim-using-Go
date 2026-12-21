# Visual Depth & Layout Examples (Non-Flat, Non-Slop)

> **Applies when:** Preventing a website or app from looking like a flat white page while staying strictly compliant with `designs/design-system.md`.
> **Keywords:** layout examples, visual depth, background, surface layering, hero, sections, dashboard, shadows, subtle grid.

Use these patterns to give interfaces warmth, hierarchy, and tactile depth **without** glassmorphism, neon glows, floating blobs, or purple-to-cyan gradients.

---

## 1. The 3-Tier Surface Ladder (Stop Flat White-on-White)
Instead of putting white cards on a pure white page, separate layers using tinted tone shifts:
1. **Canvas (`var(--bg)`):** Slightly tinted page background (e.g., warm stone or cool slate).
2. **Recessed Band / Sidebar (`var(--bg-subtle)`):** Used for alternating page sections, navigation rails, table headers, and code/stat wells so sections separate naturally without wrapping everything in borders.
3. **Elevated Surface (`var(--surface)`):** Crisp `#FFFFFF` (or raised `#21242B` in dark mode) reserved for active cards, forms, and interactive panels, framed by a `1px solid var(--border)` hairline.

---

## 2. Subtle Background Craft (No Blobs or Loud Gradients)
Add quiet atmosphere to a hero or workspace header using **CSS custom properties only**:

### Pattern A: Soft Top-Light Wash (3%–5% Tinted Atmosphere)
Gives a hero section subtle overhead lighting without visible gradient stripes:
```css
.hero-canvas {
  background-color: var(--bg);
  background-image: radial-gradient(
    ellipse 80% 50% at 50% -10%,
    color-mix(in srgb, var(--accent) 7%, transparent),
    transparent 70%
  );
}
```

### Pattern B: Quiet Architectural Grid (Technical / Developer Products)
Fades out softly at the edges so it never competes with body copy:
```css
.hero-grid {
  background-color: var(--bg);
  background-image:
    linear-gradient(to right, color-mix(in srgb, var(--border) 55%, transparent) 1px, transparent 1px),
    linear-gradient(to bottom, color-mix(in srgb, var(--border) 55%, transparent) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: linear-gradient(to bottom, var(--ink) 0%, transparent 85%);
}
```

### Pattern C: Tonal Band Rhythm (Marketing & Landing Pages)
Alternate section backgrounds (`--bg` -> `--bg-subtle` -> `--bg`) with crisp `1px solid var(--border)` top/bottom dividers. This creates strong visual pacing without drawing boxes around every paragraph.

---

## 3. Crisp Elevation & Tactile Controls
Avoid flat buttons and avoid blurry drop-shadow soup by using one restrained shadow token for floating surfaces and subtle top-edge highlight/border contrast for interactive controls:

```css
:root {
  --shadow-floating:
    0 1px 2px color-mix(in srgb, var(--ink) 6%, transparent),
    0 8px 24px -4px color-mix(in srgb, var(--ink) 8%, transparent);
}

.popover-or-modal {
  background: var(--surface);
  border: 1px solid var(--border);
  box-shadow: var(--shadow-floating);
}

.primary-button {
  background: var(--accent);
  color: var(--accent-ink);
  border: 1px solid transparent;
  transition: filter 150ms ease-out, transform 150ms ease-out;
}

.primary-button:hover {
  filter: brightness(0.94);
}
```

---

## 4. Layout Structures Beyond the Cookie-Cutter Hero

### Option A: Asymmetric Split Hero + Live Workspace Preview
- **Left (5–6 cols, left-aligned):** Eyebrow category label -> concise headline (<= 8 words) -> 1–2 sentence explanation (`max-width: 65ch`) -> 1 primary CTA + 1 quiet text/secondary action.
- **Right (6–7 cols):** A real cropped UI preview, live interactive demo, or structured data card sitting on `--bg-subtle` with a `1px solid var(--border)` frame.

### Option B: Editorial Single-Column Spec / Product Story
- Strong top bar (`1px` bottom hairline) -> wide typographic statement -> horizontal hairline divider -> 2-column or 3-column text specification table (`tabular-nums`, crisp key/value rows) instead of rounded icon-box cards.

### Option C: Dense App Shell (Dashboards & Tools)
- Fixed left navigation rail on `--bg-subtle` (`1px` right `--border`) -> sticky top filter bar -> main workspace on `--bg` with clean summary metric strip (separated by vertical hairlines, **not** 4 nested bordered boxes) -> scrollable data table on `--surface`.

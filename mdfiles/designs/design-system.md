# UI & Design System Rules

> **Applies when:** Creating or modifying any UI component, page layout, stylesheet, design token, or user-facing copy.
> **Keywords:** UI, design system, anti-slop, contrast, typography, spacing, tokens, tailwind, accessibility, states, motion.

Follow these rules whenever creating or modifying user interfaces. If the project already has a design system, component library, style guide, or design tokens, follow those strictly and use these rules only where the project is silent.

## Before You Design
- Find existing design tokens, theme files, shared UI primitives (`src/components/` or UI kit), and style guides before writing any UI. Reuse existing components instead of creating duplicate one-off buttons, inputs, or modals.
- If no tokens or visual direction exist, look in [`designs/examples/color-palettes.md`](examples/color-palettes.md) and [`designs/examples/depth-and-layouts.md`](examples/depth-and-layouts.md) to select a curated palette and surface-layering pattern—never pick random colors or leave a page flat white-on-white. State the chosen palette/direction in one line in your summary.
- Match the existing app's patterns for spacing, radius, and components before introducing new ones.

## Eliminate "AI Slop" Visual Clichés
- **No default AI palettes:** Never use indigo-to-purple or purple-to-cyan gradients, neon glows, or dark themes unless the project or request calls for one.
- **No gradient text:** Never apply gradients to headings, numbers, or buttons.
- **No glassmorphism:** Do not use `backdrop-blur`, translucent cards, or floating frosted overlays unless explicitly requested.
- **No decorative filler:** No blobs, wavy SVG backgrounds, floating badges, sparkles, or emojis in headings, buttons, or labels.
- **No left-border accent cards:** Do not give cards a thick colored left border as a visual signal.
- **No stock placeholder imagery:** Do not use random stock photos or generic illustrations as decoration. Use real project assets, or a clearly labeled neutral placeholder.
- **No cookie-cutter SaaS sections:** Avoid the default "centered hero, two pill buttons, three-column feature grid with rounded icon boxes" layout unless the task asks for that structure.
- **No invented social proof:** Never write fake metrics ("10,000+ teams", "99.9% uptime"), testimonials, logos, or awards. Use real data from the project, or placeholders marked as placeholders.

## Color, Tokens & Contrast
- **Tokens only in components:** Define raw hex values *only* inside CSS token files (`:root` or `@theme` in `globals.css`/`tokens.css`). Components and feature stylesheets must reference semantic tokens (`var(--color-*)` or Tailwind theme classes), never hardcoded hex values (`rules/design-linting.md`).
- **Three-color system:** Build each interface from one neutral ramp for surfaces and backgrounds (about 90% of the UI), one ink color for text, and one accent color used only for primary actions, links, and active states. Status colors (success, warning, error) are allowed only for status meaning.
- **Tinted neutrals & surface depth:** Avoid pure `#000000` and pure `#FFFFFF` as the main page palette. Use a 3-tier surface ladder (`--bg` tinted canvas -> `--bg-subtle` recessed section/sidebar -> `--surface` raised cards) from [`designs/examples/color-palettes.md`](examples/color-palettes.md) and subtle layering patterns from [`designs/examples/depth-and-layouts.md`](examples/depth-and-layouts.md) so the UI feels dimensional rather than flat.
- **Contrast minimums:** Body text must meet 4.5:1 against its background. Large text (24px, or 18.66px bold, and up) and UI controls must meet 3:1. Check the ratio with a tool instead of guessing (`designs/visual-verification.md`).
- **Color is never the only signal:** Pair color with an icon, label, or text for errors, status, and selection.
- **Dark mode:** Only add it when the project already supports it or the request asks for it. Implement it through the same semantic tokens, not a second hand-picked palette.

## Typography & Hierarchy
- **Use the project's fonts first.** If the project defines none, pick one distinct sans-serif for UI and body text. Do not default to Inter, Roboto, or Arial without a reason.
- **Monospace for data:** Use a monospace or `font-variant-numeric: tabular-nums` for numbers in tables, prices, counts, and timestamps so columns align.
- **Body text:** 15px to 16px with a line-height of 1.5. Use 14px only for dense UI labels and metadata, never for body prose.
- **Headings:** Keep a clear scale, such as 14, 16, 20, 24, 32, and 40px. Do not use more than five heading or text sizes on one screen.
- **Measure & overflow:** Limit prose paragraphs to 60 to 75 characters (`max-width: 65ch`). Ensure flex/grid children handling dynamic text apply `min-w-0` and explicit truncation or wrapping (`break-words`) so long strings never break layouts.
- **Hierarchy through weight, size, and spacing:** Do not rely on color alone to rank text. Use no more than two font weights in most UIs (regular and semibold).
- **Copy:** Use sentence case for headings and buttons. Do not use all caps for more than one short label. Do not use exclamation points in UI copy.

## Layout, Spacing & Density
- **Spacing scale:** Use only the 4px/8px scale: `4px, 8px, 12px, 16px, 24px, 32px, 48px, 64px`. Do not introduce arbitrary values like `13px` or `27px`.
- **Radius:** Pick one radius for controls and containers (for example, `6px` for controls and `8px` for containers). Reserve `rounded-full` strictly for avatars and small status badges. Do not mix other radii randomly.
- **Shadows:** Use at most one shadow token, and only for floating elements such as menus, popovers, and modals. Structural separation should come from borders and spacing.
- **Borders:** Use 1px solid hairline borders (`--color-border`) to structure content.
- **Alignment:** Prefer left-aligned layouts and clear grids over centering everything. Center only short, standalone content such as empty states and dialogs.
- **Whitespace:** Separate sections with spacing, not with wrapper cards around every group.
- **No card-in-card:** Never nest bordered or shadowed containers inside one another. Use flat surfaces, background shifts, or hairline dividers instead.
- **Density:** Match the product type. Dashboards and tables can be dense. Marketing and onboarding screens should breathe. Do not mix both styles on one screen.
- **Responsive:** Check layouts at 375px, 768px, and 1280px widths. No horizontal page scroll. Wide tables scroll inside their own container.

## Components, Controls & Keyboard Behavior
- **One primary action per view:** Use one filled primary button per section or view. Use secondary (outlined or subtle) and tertiary (text) buttons for everything else.
- **Buttons:** Use verb-first labels ("Save changes", "Add member"). Avoid vague labels like "Submit" or "Continue" when a specific verb works.
- **Icons:** Use one icon set across the whole interface. Pair icons with text labels for anything that is not universally understood. Icon-only buttons need an accessible name and a tooltip.
- **Touch targets:** Interactive elements must be at least 40px tall on desktop and 44px on touch screens.
- **Forms:** Labels stay visible above the field (do not rely on placeholder text as the label). Show errors next to the field that caused them and wire them with `aria-describedby`.
- **Overlays & dialogs:** Trap focus while open, close on `Escape`, and restore focus to the trigger element on close.
- **Charts:** Label axes and units. Use the project's accent and neutral colors, not the chart library's default palette. Do not use 3D or decorative chart effects.

## States
- **Interactive states:** Style explicit `hover`, `active`, `:focus-visible` (never suppress focus rings), and `disabled` states consistently.
- **Empty states:** Explain what is missing and give one clear next action. Never show a blank box.
- **Loading states:** Use skeletons that match the final layout for content that loads. Use a spinner only for short, unknown-length actions.
- **Error states:** State what went wrong in plain language and what the user can do next. Never show raw JSON, stack traces, or error codes as the main message. Log the technical detail instead (`observability/logging-errors.md`).
- **Disabled states:** Explain why an action is disabled when the reason is not obvious.
- **Accessibility states:** Every interactive element needs a visible `:focus-visible` outline and logical Tab order. Keyboard navigation must reach every action.

## Motion
- **Duration:** Use 150ms to 200ms with `ease-out` for hover, focus, and drawer or menu open and close.
- **Scope:** Animate only feedback and state changes. Do not animate page content on load.
- **Forbidden:** No continuous bounce, pulse, shimmer on static content (loading skeletons excepted), parallax, or scroll-jacking.
- **Reduced motion:** Wrap every non-essential animation in `prefers-reduced-motion` handling.

## Before You Ship a UI
Check every item before finishing a UI task (or run [`designs/review-ui-checklist.md`](review-ui-checklist.md)):
- Colors come from semantic tokens (no hardcoded hex/arbitrary values in components).
- Spacing, radius, and font sizes come from the defined scales.
- Body text contrast meets 4.5:1; controls and large text meet 3:1.
- Empty, loading, error, and long-text overflow states exist and work cleanly.
- The layout works at 375px, 768px, and 1280px with zero horizontal page scroll.
- Every interactive element is keyboard reachable with visible `:focus-visible` styling.
- Zero console errors, zero broken images, and copy contains no buzzwords, invented metrics, emojis, or exclamation points.

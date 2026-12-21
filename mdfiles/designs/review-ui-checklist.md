# UI Visual & Accessibility Review

> **Applies when:** Reviewing rendered UI changes before marking any frontend task complete.
> **Keywords:** ui review, checklist, screenshots, contrast, responsive, keyboard, focus-visible, empty state, audit:ui.

Verify the current UI implementation against [`designs/design-system.md`](design-system.md):

1. **Ensure the dev server is running.** Check if the local server (e.g., `http://localhost:3000` or `5173`) is active; if not, start it for the check and clean it up afterward.
2. **Run automated checks first:** Execute `npm run audit:ui` (pass `AUDIT_ROUTES` for all modified routes) or use Playwright MCP / browser automation at `375x812`, `768x1024`, and `1280x800` to capture screenshots and check Axe contrast, horizontal overflow, broken images, and runtime errors.
3. **Inspect the generated screenshots** in `.ui-audit/` (or via Playwright MCP) and audit the rendered UI against [`designs/design-system.md`](design-system.md):
   - **Runtime Health:** Confirm zero console errors, zero uncaught page errors, zero `5xx` responses, and zero broken images.
   - **No AI Slop:** Confirm there are no purple/cyan gradients, gradient text, unrequested glassmorphism, decorative blobs/emojis, left-border accent cards, or invented metrics.
   - **Color & Contrast:** Confirm semantic token usage (3-color system: tinted neutral ramp + 1 ink + 1 accent) and zero WCAG contrast failures.
   - **Layout, Overflow & Spacing:** Confirm left-aligned hierarchy, strict 4px/8px spacing, no card-in-card nesting, clean wrapping/truncation of long strings, and zero horizontal scroll at `375px`.
   - **Keyboard & Interaction:** Verify Tab navigation reaches every interactive control with visible `:focus-visible` styling, and modals/drawers close on `Escape` and restore focus.
   - **States & Copy:** Verify empty, loading, error, and disabled states exist, button labels are verb-first, and copy has zero exclamation points or buzzwords.
4. **Fix all issues found** and re-run checks until `audit:ui` passes cleanly.
5. **Report verified evidence:** State exact routes tested, viewports checked, screenshot paths reviewed, and fixes applied.

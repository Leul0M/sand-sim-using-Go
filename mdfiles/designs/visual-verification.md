# Visual Verification & Browser Audit Setup

> **Applies when:** Setting up automated browser screenshots, WCAG contrast checks, horizontal overflow audits, or Playwright MCP.
> **Keywords:** playwright, axe-core, contrast, viewport, responsive, screenshots, ui-audit, horizontal overflow, a11y.

Use Playwright MCP and `@axe-core/playwright` to visually verify UI changes against [`designs/design-system.md`](design-system.md) across mobile, tablet, and desktop viewports before marking any frontend task complete.

---

## 1. Connect Playwright MCP to Your Coding Agent

### Claude Code (CLI)
Run this once to add Playwright MCP globally (or pass `--scope project` to write `.mcp.json` in your repo; pin a specific version instead of `@latest` for reproducible builds):
```bash
claude mcp add playwright -- npx -y @playwright/mcp@latest --headless
```

### Project `.mcp.json` (Claude Code / Cursor / Windsurf)
Add this to `.mcp.json` at the root of your starter template so every project has headless browser access out of the box (pin `@playwright/mcp@<version>` in team repos):
```json
{
  "mcpServers": {
    "playwright": {
      "type": "stdio",
      "command": "npx",
      "args": [
        "-y",
        "@playwright/mcp@latest",
        "--headless",
        "--browser=chromium",
        "--viewport-size=1280,800"
      ]
    }
  }
}
```

---

## 2. Automated Multi-Route, Contrast & Runtime Audit Script
Install Playwright and Axe-Core as dev dependencies so your agent can run a single deterministic command to check contrast ratios (`4.5:1`), ARIA rules, horizontal overflow (identifying offending elements), runtime console/HTTP errors, broken images, and capture screenshots at `375px`, `768px`, and `1280px`.

### Install
```bash
npm install -D @playwright/test @axe-core/playwright
npx playwright install chromium
```

### `scripts/ui-audit.mjs`
```js
import { chromium } from "playwright";
import AxeBuilder from "@axe-core/playwright";
import fs from "node:fs";
import path from "node:path";

const BASE_URL = process.env.AUDIT_URL || "http://localhost:3000";
const ROUTES = (process.env.AUDIT_ROUTES || "/").split(",").map((r) => r.trim());
const OUT_DIR = ".ui-audit";
const VIEWPORTS = [
  { name: "mobile", width: 375, height: 812 },
  { name: "tablet", width: 768, height: 1024 },
  { name: "desktop", width: 1280, height: 800 }
];

fs.mkdirSync(OUT_DIR, { recursive: true });

const browser = await chromium.launch();
let hasErrors = false;

try {
  for (const route of ROUTES) {
    const safeRoute = route === "/" ? "home" : route.replace(/^\/+|[^a-zA-Z0-9-_]+/g, "-");
    const targetUrl = new URL(route, BASE_URL).toString();

    for (const vp of VIEWPORTS) {
      const context = await browser.newContext({ viewport: { width: vp.width, height: vp.height } });
      const page = await context.newPage();

      const runtimeErrors = [];
      page.on("pageerror", (err) => runtimeErrors.push(`pageerror: ${err.message}`));
      page.on("console", (msg) => {
        if (msg.type() === "error") runtimeErrors.push(`console.error: ${msg.text()}`);
      });
      page.on("response", (res) => {
        if (res.status() >= 500) runtimeErrors.push(`HTTP ${res.status()}: ${res.url()}`);
      });

      try {
        await page.goto(targetUrl, { waitUntil: "networkidle", timeout: 15000 });
      } catch (err) {
        console.error(`[FAIL] ${route} (${vp.name}): Failed to reach ${targetUrl}. Is the dev server running? (${err.message})`);
        hasErrors = true;
        await context.close();
        continue;
      }

      await page.evaluate(() => document.fonts.ready);

      // 1. Capture full-page screenshot for visual inspection
      await page.screenshot({
        path: path.join(OUT_DIR, `${safeRoute}-${vp.name}-${vp.width}px.png`),
        fullPage: true
      });

      // 2. Check horizontal overflow and identify offending elements
      const overflow = await page.evaluate(() => {
        const docWidth = document.documentElement.clientWidth;
        const hasOverflow = document.documentElement.scrollWidth > docWidth;
        if (!hasOverflow) return { hasOverflow: false, offenders: [] };
        const offenders = [...document.querySelectorAll("*")]
          .filter((el) => el.getBoundingClientRect().right > docWidth + 1)
          .slice(0, 5)
          .map((el) => `${el.tagName.toLowerCase()}${el.id ? `#${el.id}` : ""}${el.className && typeof el.className === "string" ? `.${el.className.trim().split(/\s+/).slice(0, 2).join(".")}` : ""}`);
        return { hasOverflow: true, offenders };
      });
      if (overflow.hasOverflow) {
        console.error(`[FAIL] ${route} ${vp.name} (${vp.width}px): Horizontal overflow (${overflow.offenders.join(", ") || "root"}).`);
        hasErrors = true;
      }

      // 3. Check for broken images
      const brokenImages = await page.evaluate(() =>
        [...document.images].filter((img) => img.complete && img.naturalWidth === 0).map((img) => img.src)
      );
      if (brokenImages.length > 0) {
        console.error(`[FAIL] ${route} ${vp.name}: Broken images: ${brokenImages.join(", ")}`);
        hasErrors = true;
      }

      // 4. Fail on runtime console/page/5xx errors
      if (runtimeErrors.length > 0) {
        console.error(`[FAIL] ${route} ${vp.name}: Runtime errors:\n  - ${runtimeErrors.join("\n  - ")}`);
        hasErrors = true;
      }

      // 5. Run WCAG 2.1 AA accessibility & color-contrast audit
      const axeResults = await new AxeBuilder({ page })
        .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
        .analyze();

      if (axeResults.violations.length > 0) {
        console.error(`[FAIL] ${route} ${vp.name} (${vp.width}px): ${axeResults.violations.length} a11y/contrast violations:`);
        for (const v of axeResults.violations) {
          console.error(`  - [${v.impact}] ${v.id}: ${v.help} (${v.nodes.length} elements)`);
        }
        hasErrors = true;
      }

      await context.close();
    }
  }
} finally {
  await browser.close();
}

if (hasErrors) {
  process.exit(1);
}
console.log(`PASS: Audited ${ROUTES.length} route(s) across ${VIEWPORTS.length} viewports with zero contrast, overflow, or runtime errors.`);
```

### Add to `package.json` (and `.gitignore`)
Add `.ui-audit/` to `.gitignore` so audit screenshots are never committed, and configure routes via `AUDIT_ROUTES`:
```json
{
  "scripts": {
    "audit:ui": "node scripts/ui-audit.mjs"
  }
}
```

Example multi-route run:
```bash
AUDIT_URL=http://localhost:3000 AUDIT_ROUTES="/,/login,/dashboard" npm run audit:ui
```

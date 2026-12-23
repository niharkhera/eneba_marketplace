# Eneba Design System (extracted from eneba.com)

**Source:** live scrape of `eneba.com` HTML + `static.eneba.games/main.*.css` on
2026-12-22. `theme-color` meta = `#4618AC`. Colors ranked by frequency in production
CSS. Dark theme. **Correction:** Eneba's signature accent is golden **yellow**
(`#FAD318`), not orange.

## 1. Raw brand colors (most frequent first)

| Hex | Role (observed) | Freq |
|-----|-----------------|------|
| `#FAD318` | Signature yellow — primary CTA / highlight | ★★★ |
| `#4618AC` | Brand violet (theme-color) | ★★★ |
| `#351183` | Deep violet surface | ★★★ |
| `#5825CC` | Violet strong / hover | ★★ |
| `#1F0A4D` | Deepest indigo — page background | ★★ |
| `#2C0E6C` | Deep violet — raised surface | ★★ |
| `#3C1395` | Violet mid | ★ |
| `#23C299` | Teal-green — success / in-stock | ★★ |
| `#D32252` | Pink-red — sale / discount badge | ★★ |
| `#E76A8C` | Soft pink — sale accents | ★ |
| `#EB002E` | Red — error / urgent | ★ |
| `#F0A613` | Amber — secondary accent / warning | ★ |
| `#B3AAC9` | Muted lavender-grey — secondary text | ★★ |
| `#DCD8E6` | Light lavender-grey — labels / dividers | ★ |
| `#C5B1F1` | Light violet tint | ★ |
| `#FFFFFF` / `#000000` | White / black | ★★★ |

## 2. Semantic tokens (use these in code)

| Token | Value | Use |
|-------|-------|-----|
| `--color-brand` | `#4618AC` | Primary brand, links, active states |
| `--color-brand-strong` | `#5825CC` | Hover / pressed brand |
| `--color-brand-soft` | `#C5B1F1` | Tints, subtle highlights on dark |
| `--color-cta` | `#FAD318` | **Primary buttons / key CTAs** (text on it: `#1F0A4D`) |
| `--color-cta-hover` | `#F0A613` | CTA hover (amber shift) |
| `--color-success` | `#23C299` | Success, in-stock, positive price |
| `--color-sale` | `#D32252` | Discount badges, -% labels |
| `--color-danger` | `#EB002E` | Errors, destructive |
| `--bg-base` | `#1F0A4D` | Page background (deep indigo) |
| `--bg-raised` | `#2C0E6C` | Cards, panels |
| `--bg-overlay` | `#351183` | Popovers, dropdowns, hover rows |
| `--bg-neutral` | `#211D2C` | Neutral dark card (non-violet) |
| `--text-primary` | `#FFFFFF` | Headings, primary text |
| `--text-secondary` | `#DCD8E6` | Body text |
| `--text-muted` | `#B3AAC9` | Captions, placeholders |
| `--border-subtle` | `rgba(255,255,255,.1)` | Dividers, card borders |
| `--border-strong` | `rgba(255,255,255,.25)` | Inputs, focus rings |
| `--scrim` | `rgba(0,0,0,.4)` | Modal backdrops, image overlays |

## 3. Typography

| Property | Value |
|----------|-------|
| Primary font | `"Metropolis", Arial, Helvetica, sans-serif` (Metropolis is free/open-source — self-host) |
| Mono font | `"metropolis-monospace", monospace` |
| Root convention | Eneba uses `html{font-size:62.5%}` so `1rem = 10px` |

| Step | Size | Typical use |
|------|------|-------------|
| xs | 12px | captions, badges, meta |
| sm | 14px | body, labels (most common) |
| md | 16px | emphasized body, inputs |
| lg | 20px | card titles, section subheads |
| xl | 24px | section headings |
| 2xl | 30px | page titles |
| 3xl | 48px | hero |

## 4. Radius & spacing

| Radius | Value | Use |
|--------|-------|-----|
| sm | 3px | badges, tags, inputs |
| md | 5px | buttons, cards (default) |
| lg | 8px | larger cards |
| xl | 12px | modals, feature panels |
| pill | 20–40px | chips, pill buttons, avatars |

**Spacing scale (proposed, 4px base):** 4 · 8 · 12 · 16 · 24 · 32 · 48 · 64.

## 5. Component conventions (observed)

| Component | Notes |
|-----------|-------|
| Primary button | Yellow `#FAD318` bg, dark `#1F0A4D` text, radius 5px, bold |
| Secondary button | Violet `#4618AC` bg or outlined on dark |
| Product card | Dark raised surface, cover image, title (sm), price, sale badge (pink-red) |
| Discount badge | Pink-red `#D32252`, white text, small pill |
| Header | Dark, brand logo, app-wide search bar, auth/cart actions |
| Price | White/large; original price struck-through muted; discount in pink-red |

## 6. Notes for implementation
- Self-host Metropolis (woff2) in `/frontend` to avoid any paid font CDN (ADR-0006).
- Encode tokens as CSS custom properties on `:root` + a Tailwind/theme config.
- These are extracted/approximate; refine against the live site in Phase 3 using the
  browser/Playwright for pixel checks on key screens.

---
name: Kinetic Craft
colors:
  surface: '#fef9f1'
  surface-dim: '#ded9d2'
  surface-bright: '#fef9f1'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f8f3eb'
  surface-container: '#f2ede6'
  surface-container-high: '#ede7e0'
  surface-container-highest: '#e7e2da'
  on-surface: '#1d1b17'
  on-surface-variant: '#464555'
  inverse-surface: '#32302b'
  inverse-on-surface: '#f5f0e8'
  outline: '#777586'
  outline-variant: '#c8c4d7'
  surface-tint: '#5146da'
  primary: '#4335cc'
  on-primary: '#ffffff'
  primary-container: '#5c52e5'
  on-primary-container: '#eae6ff'
  inverse-primary: '#c4c0ff'
  secondary: '#006c49'
  on-secondary: '#ffffff'
  secondary-container: '#6cf8bb'
  on-secondary-container: '#00714d'
  tertiary: '#7c4100'
  on-tertiary: '#ffffff'
  tertiary-container: '#9f5500'
  on-tertiary-container: '#ffe3d0'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#e3dfff'
  primary-fixed-dim: '#c4c0ff'
  on-primary-fixed: '#110068'
  on-primary-fixed-variant: '#3827c2'
  secondary-fixed: '#6ffbbe'
  secondary-fixed-dim: '#4edea3'
  on-secondary-fixed: '#002113'
  on-secondary-fixed-variant: '#005236'
  tertiary-fixed: '#ffdcc3'
  tertiary-fixed-dim: '#ffb77d'
  on-tertiary-fixed: '#2f1500'
  on-tertiary-fixed-variant: '#6e3900'
  background: '#fef9f1'
  on-background: '#1d1b17'
  surface-variant: '#e7e2da'
typography:
  display-hero:
    fontFamily: Plus Jakarta Sans
    fontSize: 44px
    fontWeight: '700'
    lineHeight: 52px
    letterSpacing: -0.03em
  display-hero-mobile:
    fontFamily: Plus Jakarta Sans
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 38px
    letterSpacing: -0.02em
  headline-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 30px
    fontWeight: '600'
    lineHeight: 38px
    letterSpacing: -0.02em
  headline-lg-mobile:
    fontFamily: Plus Jakarta Sans
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
    letterSpacing: -0.015em
  headline-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 22px
    fontWeight: '600'
    lineHeight: 30px
    letterSpacing: -0.015em
  headline-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 26px
    letterSpacing: -0.01em
  body-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 26px
    letterSpacing: -0.005em
  body-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 22px
    letterSpacing: 0em
  body-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 13px
    fontWeight: '400'
    lineHeight: 18px
    letterSpacing: 0em
  label-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 12px
    fontWeight: '600'
    lineHeight: 16px
    letterSpacing: 0.02em
  label-code:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
    letterSpacing: -0.01em
  label-caps:
    fontFamily: JetBrains Mono
    fontSize: 11px
    fontWeight: '600'
    lineHeight: 14px
    letterSpacing: 0.06em
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  gutter: 1.5rem
  gutter-mobile: 1rem
  margin: 2.5rem
  margin-mobile: 1.25rem
  space-xs: 0.25rem
  space-sm: 0.5rem
  space-md: 1rem
  space-lg: 1.5rem
  space-xl: 2.5rem
---

## Brand & Style

This design system embodies human warmth, intellectual clarity, and artisan precision. Built for finding co-founders, early teammates, and creative collaborators, the aesthetic bridges the calm editorial focus of Notion and ReadCV with the crisp mechanical utility of Linear and Craft.

### Tone & Personality
- **Warm & Grounded:** Welcoming, tactful, and organic. It replaces sterile digital whites and clinical blues with creamy limestone, raw linen, and mineral pigments.
- **Editorial & Clear:** Typographic precision and generous negative space make every builder profile, project log, and skill taxonomy feel thoughtfully published.
- **Tactile Minimalism:** Interfaces feature purposeful, feather-light boundaries, subtle physical grain, and delicate hairline dividers reminiscent of fine stationery.

### Design Movement
**Organic Modernism & Warm Minimalism:** A structured, grid-governed workspace that prioritizes serene surfaces, low-fatigue contrast, muted natural accents, and micro-interactions that feel responsive and physical rather than flashy.

## Colors

The color system relies on natural stone undertones, vegetal dyes, and earthenware shades rather than synthetic spectrums.

### Surface Tiers & Neutral Scales
- **Canvas Base (`#FAF8F5`):** Warm unbleached paper / limestone. The default canvas for browsing and creation.
- **Surface Raised (`#FFFFFF`):** Pure warm white for elevated profile cards, sheets, and active inspector panes.
- **Surface Recessed (`#F2EFE9`):** Sunken wells, keyboard command backgrounds, and tag containers.
- **Surface Inset / Border (`#E6E2D8`):** Organic hairline dividers with high tactile definition and low optical noise.
- **Neutral Foreground Text (`#1C1917`):** Deep warm obsidian for primary text; guarantees WCAG AAA legibility against canvas tones.
- **Muted Foreground (`#716E68`):** Weathered silt for secondary metadata, timestamps, and subtle indicators.

### Accents & State Semantics
- **Primary Brand Accent (`#5C52E5` - Mineral Iris):** Used for primary conversion triggers, active navigation items, verified badges, and collaborative highlights.
- **Secondary Accent (`#10B981` - Highland Sage):** Used for builder availability states ("Open to teaming up"), positive endorsements, and ship streaks.
- **Tertiary Accent (`#D97706` - Warm Terracotta/Amber):** Applied to active sprint badges, bounty indicators, and contextual bookmarks.
- **Surface Dark Alternate (`#181716` / `#22201E`):** Available for focused view modes, code terminals, or high-focus discovery sessions without cold neon casts.

## Typography

Typography pairs human warmth with engineering precision. 

- **Primary Typeface (Plus Jakarta Sans):** Selected for its open apertures, geometric stability, and warm humanist terminal strokes. It feels welcoming in dense narrative biographies yet structured in lists and metadata tables.
- **Secondary Monospace Typeface (JetBrains Mono):** Introduced for technical builders, repository statistics, timestamp badges, tech-stack tags, and status chips. It adds a subtle craft-driven feel to builder achievements.
- **Rhythm & Optical Balances:** Running text utilizes comfortable line-height multipliers (1.5x–1.65x) to encourage continuous reading across builder portfolios and project case studies. All headings over 20px enforce slight negative tracking (`-0.01em` to `-0.03em`) for optical tightness.

## Layout & Spacing

The layout is built on a responsive 12-column fluid grid that locks to a maximum readable content width of 1280px on desktop screens.

### Structure & Hierarchy
- **Desktop (>= 1024px):** 12-column structure with `margin: 2.5rem` and `gutter: 1.5rem`. Side-by-side feed views pair a persistent left-rail navigation (240px fixed), a fluid central discovery card feed (max-w 680px), and an optional contextual inspector/profile sheet (360px).
- **Tablet (768px - 1023px):** 8-column layout. Left navigation collapses to an unobtrusive slim icon rail (64px) with flexible main canvas (`gutter: 1.25rem`).
- **Mobile (< 768px):** 4-column layout with `margin-mobile: 1.25rem` and `gutter-mobile: 1rem`. Full edge-to-screen fluidity with pinned bottom contextual actions.

### Spacing Cadence
- Micro adjustments within inputs, buttons, and chips adhere strictly to `space-xs` (4px) and `space-sm` (8px).
- Inter-component stacking and card interior padding use `space-md` (16px) and `space-lg` (24px).
- Major structural separations between profile segments, experience entries, and project collections employ `space-xl` (40px).

## Elevation & Depth

This design system avoids high-contrast drop shadows, synthetic neon glows, and muddy blur filters. Depth is generated through **tonal layering**, **tactile hairline borders**, and **sun-dappled ambient diffusion**.

### Layer Architecture
1. **Bedrock Canvas (`#FAF8F5`):** The zero-elevation warm stone plane.
2. **Elevated Surfaces (`#FFFFFF`):** Primary cards, discovery candidate profiles, and dynamic menus. Elevated via a dual-layer hairline: an inner `1px solid rgba(230, 226, 216, 0.8)` border paired with an ambient tinted shadow (`0 2px 8px -2px rgba(80, 72, 60, 0.05), 0 12px 24px -6px rgba(80, 72, 60, 0.04)`).
3. **Float & Modals:** Overlay drawers, command bars (Cmd+K), and hover previews. Elevated with an explicit border `1px solid #E6E2D8` plus deep atmospheric dispersion: `0 20px 32px -8px rgba(35, 30, 25, 0.08)`.
4. **Sunken Controls:** Form inputs, search fields, and inactive filter pills employ an inset surface (`#F2EFE9`) with no drop shadow, grounding interactive targets into the canvas.

## Shapes

The shape system employs an organic geometry with smooth, friendly corners that feel refined rather than toy-like.

- **Level 2 (Rounded - 8px / 0.5rem base):** Interactive controls, standard buttons, text input fields, and profile chips feature an 8px radius.
- **Large Objects (`rounded-lg` - 16px / 1rem):** Builder discovery cards, team workspace pods, showcase media tiles, and modal dialogs.
- **Pill / Fully Rounded:** Reserved exclusively for status signals ("Open for Cofounder"), skill tags, and active filters to distinguish categorical metadata from clickable rectangular surfaces.

## Components

### Buttons
- **Primary:** Background in `#5C52E5`, text in `#FFFFFF`, font-weight 600. Subtle top inner highlight (`inset 0 1px 0 rgba(255, 255, 255, 0.2)`), no outer glow. Hover darkens to `#4F46E5` with smooth 150ms ease.
- **Secondary / Subtle:** Surface `#FFFFFF`, border `1px solid #E6E2D8`, text `#1C1917`. On hover, surface changes to `#F2EFE9`.
- **Ghost:** Transparent background, text `#716E68`, hover reveals `#F2EFE9` background with text `#1C1917`.

### Discovery & Profile Cards
- **Base Style:** `#FFFFFF` fill, `1px solid #E6E2D8` tactile boundary, `16px` border-radius, generous `24px` internal padding.
- **Hover Micro-interaction:** Rather than lifting upward with exaggerated transforms, hover states trigger a transition to border color `#D7D1C3` and a soft Iris hint on builder usernames (`#5C52E5`).

### Chips & Badges
- **Skill Chips:** Monospaced label (`label-code`), height 24px, background `#F2EFE9`, text `#716E68`, border `1px solid #E6E2D8`, radius 9999px.
- **Availability Indicator:** Pill-shaped badge featuring a subtle pulsing dot in Highland Sage (`#10B981`) next to `12px` text: "Looking for Co-founder".

### Input Fields & Search
- Surface `#F2EFE9` in default state, transitioning to `#FFFFFF` upon focus. Border transitions from `#E6E2D8` to `#5C52E5` with an accompanying subtle outline ring of `0 0 0 3px rgba(92, 82, 229, 0.12)`.
- Placeholder text in `#9E9A90`. Search prefixes display a warm monospaced keyboard indicator (`/` or `⌘K`).

### Selection Controls (Checkboxes & Radios)
- Rounded-square checkboxes (6px radius) and circular radio targets using a crisp `1.5px` border in `#C8C2B4`. Checked states fill with `#5C52E5` and present an optic white icon glyph.

### Lists & Activity Feeds
- Unbordered list rows separated by `1px` hairlines (`#E6E2D8`). Interactive rows show an edge-to-edge `#F8F6F1` highlight on hover with an ease-in-out transition.
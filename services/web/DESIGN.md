# Web Design System

This document is the source of truth for the web service's visual language. It defines tokens and the rules for using them. The values are implemented in `app/globals.css`; fonts are loaded in `lib/fonts.ts`. Components in `components/ui` are consumers of these foundations. Tokens and primitives are ported from the Slop prototype in `slop/`; the port is phased, so legacy exceptions are marked deprecated below until their consumers migrate.

For component structure, state ownership, placement, and testing, see the React Component Design Guidelines in `AGENTS.md`.

## Principles

- **Dark-first.** Dark is the default theme. Light is supported through the same semantic tokens, never a separate palette.
- **Semantic over literal.** Surfaces and text use semantic color tokens. Raw palette classes are reserved for the brand accents and data visualization listed below.
- **Indigo primary.** `--primary` is the single accent in both themes. The blue-to-purple brand gradient is a deprecated legacy treatment; do not use it in new code.
- **Motion is quiet.** Transitions are short; decorative motion loops slowly and never blocks interaction.

## Theme

Theme is class-based: `.dark` on the root element switches every token. The system preference can override the default. Theme changes do not animate.

## Color tokens

Values are HSL so opacity modifiers (`/50`, `/80`) and dark-mode inversion behave consistently.

### Light

| Token | Value | Role |
| --- | --- | --- |
| `background` | `hsl(240 7.7% 97.5%)` | App canvas |
| `foreground` | `hsl(0 0% 7.8%)` | Primary text |
| `card` | `hsl(0 0% 100%)` | Raised surfaces |
| `card-foreground` | `hsl(0 0% 7.8%)` | Text on cards |
| `popover` | `hsl(0 0% 100%)` | Floating surfaces |
| `popover-foreground` | `hsl(0 0% 7.8%)` | Text in popovers |
| `primary` | `hsl(243.4 74% 57.8%)` | Primary controls, links, active indicators |
| `primary-foreground` | `hsl(0 0% 100%)` | Text on primary |
| `primary-container` | `hsl(246.5 46.9% 19.2%)` | Focus reach, selected containers, text selection |
| `primary-fixed-dim` | `hsl(247.7 53.4% 14.3%)` | Fixed inset ring on interactive hover |
| `secondary` | `hsl(240 8.6% 93.1%)` | Secondary controls |
| `secondary-foreground` | `hsl(0 0% 7.8%)` | Text on secondary |
| `muted` | `hsl(240 7.7% 94.9%)` | Muted surfaces, tracks |
| `muted-foreground` | `hsl(240 4.1% 38.4%)` | Supporting text |
| `accent` | `hsl(240 9.5% 91.8%)` | Hover/focus surface |
| `accent-foreground` | `hsl(0 0% 7.8%)` | Text on accent |
| `destructive` | `hsl(350.5 43% 43.3%)` | Errors, destructive actions |
| `destructive-foreground` | `hsl(348 100% 98%)` | Text on destructive |
| `border` | `hsl(240 5.9% 90%)` | Default borders (legacy value during migration) |
| `input` | `hsl(240 5.9% 90%)` | Field borders (legacy value during migration) |
| `ring` | `hsl(243.4 74% 57.8%)` | Focus ring |
| `surface` | `hsl(240 7.7% 97.5%)` | Page-level surface |
| `surface-low` | `hsl(240 6.7% 94.1%)` | Recessed panels, skeletons |
| `surface-lowest` | `hsl(0 0% 100%)` | Inputs, raised panels |
| `surface-high` | `hsl(240 9.5% 91.8%)` | Elevated muted surface |
| `surface-highest` | `hsl(240 10.3% 88.6%)` | Highest muted surface |
| `outline` | `hsl(240 5.2% 33.9%)` | Strong outline |
| `outline-variant` | `hsl(240 3.8% 46.1%)` | Panel/input borders, usually at `/20` opacity |
| `radius` | `0.5rem` | Legacy base radius; new primitives use `rounded-none` |

### Dark

| Token | Value | Role |
| --- | --- | --- |
| `background` | `hsl(0 0% 10.2%)` | App canvas |
| `foreground` | `hsl(0 0% 98%)` | Primary text |
| `card` | `hsl(0 0% 12.5%)` | Raised surfaces |
| `card-foreground` | `hsl(0 0% 98%)` | Text on cards |
| `popover` | `hsl(0 0% 12.5%)` | Floating surfaces |
| `popover-foreground` | `hsl(0 0% 98%)` | Text in popovers |
| `primary` | `hsl(243.4 74% 57.8%)` | Primary controls, links, active indicators |
| `primary-foreground` | `hsl(0 0% 100%)` | Text on primary |
| `primary-container` | `hsl(246.5 46.9% 19.2%)` | Focus reach, selected containers, text selection |
| `primary-fixed-dim` | `hsl(247.7 53.4% 14.3%)` | Fixed inset ring on interactive hover |
| `secondary` | `hsl(0 0% 16.5%)` | Secondary controls |
| `secondary-foreground` | `hsl(0 0% 98%)` | Text on secondary |
| `muted` | `hsl(0 0% 12.5%)` | Muted surfaces, tracks |
| `muted-foreground` | `hsl(240 5% 64.9%)` | Supporting text |
| `accent` | `hsl(0 0% 16.5%)` | Hover/focus surface |
| `accent-foreground` | `hsl(0 0% 98%)` | Text on accent |
| `destructive` | `hsl(350.5 43% 43.3%)` | Errors, destructive actions |
| `destructive-foreground` | `hsl(348 100% 98%)` | Text on destructive |
| `border` | `hsl(240 3.7% 15.9%)` | Default borders (legacy value during migration) |
| `input` | `hsl(240 3.7% 15.9%)` | Field borders (legacy value during migration) |
| `ring` | `hsl(243.4 74% 57.8%)` | Focus ring |
| `surface` | `hsl(0 0% 10.2%)` | Page-level surface |
| `surface-low` | `hsl(0 0% 12.5%)` | Recessed panels, skeletons |
| `surface-lowest` | `hsl(0 0% 7.1%)` | Inputs, raised panels |
| `surface-high` | `hsl(0 0% 16.5%)` | Elevated muted surface |
| `surface-highest` | `hsl(0 0% 20.8%)` | Highest muted surface |
| `outline` | `hsl(240 5% 64.9%)` | Strong outline |
| `outline-variant` | `hsl(240 3.8% 46.1%)` | Panel/input borders, usually at `/20` opacity |
| `radius` | `0.5rem` | Legacy base radius; new primitives use `rounded-none` |

### Sidebar tokens

| Token | Light | Dark |
| --- | --- | --- |
| `sidebar` | `hsl(0 0% 100%)` | `hsl(0 0% 12.5%)` |
| `sidebar-foreground` | `hsl(0 0% 7.8%)` | `hsl(0 0% 98%)` |
| `sidebar-primary` | `hsl(243.4 74% 57.8%)` | `hsl(243.4 74% 57.8%)` |
| `sidebar-primary-foreground` | `hsl(0 0% 100%)` | `hsl(0 0% 100%)` |
| `sidebar-accent` | `hsl(240 8.6% 93.1%)` | `hsl(0 0% 16.5%)` |
| `sidebar-accent-foreground` | `hsl(0 0% 7.8%)` | `hsl(0 0% 98%)` |
| `sidebar-border` | `hsl(220 13% 91%)` | `hsl(240 3.7% 15.9%)` |
| `sidebar-ring` | `hsl(243.4 74% 57.8%)` | `hsl(243.4 74% 57.8%)` |

### Chart tokens

Chart tokens keep their pre-migration web values until data views migrate. Do not redefine them in feature code.

| Token | Light | Dark |
| --- | --- | --- |
| `chart-1` | `hsl(12 76% 61%)` | `hsl(220 70% 50%)` |
| `chart-2` | `hsl(173 58% 39%)` | `hsl(160 60% 45%)` |
| `chart-3` | `hsl(197 37% 24%)` | `hsl(30 80% 55%)` |
| `chart-4` | `hsl(43 74% 66%)` | `hsl(280 65% 60%)` |
| `chart-5` | `hsl(27 87% 67%)` | `hsl(340 75% 55%)` |

## Brand palette

Deprecated legacy exceptions. Raw palette classes below are grandfathered only where existing components already use them (brand gradient variants, `success`/`brandSoft` badges, ambient auth wash, analysis glows); do not use them in new code. New code uses semantic tokens, including `--primary` indigo. They do not change between themes; adjust opacity for dark surfaces.

| Name | Scale | Use |
| --- | --- | --- |
| Brand blue | `blue-500` / `blue-600` / `blue-700` | Gradient start, links, active indicators, glows |
| Brand purple | `purple-500` / `purple-600` / `purple-700` | Gradient end, AI-associated data |
| Ambient cyan | `cyan-300` / `cyan-500` | Background gradient and progress sweeps only |
| Success | `emerald-500` / `emerald-600` | Positive results, human-authored data |
| Danger | `red-400` / `red-600` | Errors and destructive emphasis |
| Tooltip | `tooltip` token (`hsl(240 5% 26%)`) | Tooltip surface with white text, both themes |

The legacy brand gradient is `from-blue-600 to-purple-600`, with `hover:from-blue-700 hover:to-purple-700` and a `shadow-blue-500/20` glow, retained only on the deprecated `brand` button/badge variants until their consumers migrate. The extended ambient form is `from-purple-300/30 via-blue-300/30 to-cyan-300/30`, reduced to `/20` opacity in dark mode.

## Primary and secondary schemes

**Structural primary** is the semantic default: `bg-primary text-primary-foreground` — indigo with white text in both themes. It is the default for buttons and badges, and the single accent on a view.

**Brand primary** (deprecated) is the legacy gradient CTA kept on the `brand` button variant until its remaining consumers migrate. Do not use it for new actions; use structural primary for the single highest-intent action on a view.

Secondary treatments, from heaviest to lightest:

- **Secondary** — `bg-surface-low text-secondary-foreground` with `interactive-hover-primary` and a `border-outline-variant/20` border. For companion actions.
- **Outline** — `bg-surface-lowest text-foreground` with `border-outline-variant/20` and `interactive-hover-primary`. For non-featured choices.
- **Ghost** — transparent with `interactive-hover-primary`. For toolbar and navigation actions.
- **Link** — `text-primary underline-offset-4 hover:text-primary/80 hover:underline`. For inline navigation.

Destructive is `bg-destructive text-destructive-foreground` with `interactive-hover-destructive` and a destructive focus ring.

## Typography

| Font | Utility | Role |
| --- | --- | --- |
| Inter | `font-sans` | Default UI font — body copy, forms, tables, data |
| Space Grotesk | `font-mono` | Labels and buttons — uppercase, tracked (`tracking-[0.18em]` labels, `tracking-[0.16em]` buttons) |
| Teko | `font-display` | Legacy display — existing page/section headings, metric values, CTA labels; do not use in new code |
| Merriweather | `font-editorial` | Editorial body — long-form descriptive paragraphs such as hero copy |

The four families are exposed as CSS variables `--font-inter`, `--font-space-grotesk`, `--font-teko`, and `--font-merriweather`, mapped to the utilities above. Use them explicitly where listed; do not use display or editorial fonts for dense UI text.

### Type scale

| Context | Treatment |
| --- | --- |
| Hero headline | `text-5xl sm:text-6xl lg:text-8xl font-extrabold tracking-tighter` |
| Hero body | `text-sm lg:text-lg leading-relaxed tracking-wide`, `font-editorial`, `max-w-2xl` |
| Section / page heading | `text-2xl sm:text-3xl font-medium`, `font-display` |
| Card title | `text-xl sm:text-2xl font-semibold` |
| Metric / price | `text-3xl sm:text-4xl font-extrabold leading-none tracking-tight`, `font-display` |
| Body | `text-sm sm:text-base leading-relaxed` |
| Eyebrow / status label | `text-[11px] font-medium uppercase tracking-[0.18em]`, `font-mono` |
| Field label | `text-[11px] font-medium uppercase tracking-[0.18em]`, `font-mono` (via `Label`) |

## Radius and shape

| Element | Radius |
| --- | --- |
| Controls (buttons, badges, small chips) | `rounded-none` |
| Inputs, cards, panels | `rounded-none` |
| Large surfaces, pricing cards (legacy) | `rounded-xl` |
| Analysis panels | `rounded-2xl` |
| Pills, avatars, progress tracks, indicators | `rounded-full` |

The base token is `0.5rem` (legacy during migration); derived radii are `0.6`, `0.8`, `1.4`, `1.8`, `2.2`, and `2.6` times that value. Ported primitives (button, input, card, badge, skeleton, input group) use `rounded-none` explicitly; do not introduce new rounded treatments for controls or panels until the token flips.

## Layout and spacing

- The app shell is `min-h-screen flex flex-col`; the main column grows to fill it.
- Landing content uses `max-w-5xl mx-auto` with `px-4 sm:px-6` gutters.
- Card padding is `p-6`; section rhythm is `space-y-8`, with `mt-8` between blocks inside cards.
- Lists use `space-y-4`; icon/text pairs use `gap-2` or `gap-3`.
- Dividers are `h-px w-full bg-black/10 dark:bg-white/10`.
- Standard icon size is `size-4`; larger affordances use `size-5`.

## Surfaces and elevation

Base surfaces are flat: `bg-background`/`bg-card` with `border-border`. Panels and cards use the surface scale with a hairline ring instead of shadow: `bg-surface-lowest` (`Panel`) or `bg-surface-low` (`SurfacePanel`) with `ring-1 ring-outline-variant/20`.

Floating and featured surfaces use a glass treatment (legacy, deprecated):

- Light: `bg-white/70 backdrop-blur-sm border-black/10`
- Dark: `bg-black/40 backdrop-blur-sm border-white/10`, elevated to `bg-black/60` for analysis panels

Shadows are subtle and tinted: `shadow-sm` for small cards, `shadow-lg shadow-blue-500/20` for featured cards and CTAs, and a wide `0 20px 40px -15px` blue-tinted shadow for pricing cards on hover.

## Motion

| Duration | Use |
| --- | --- |
| `200ms` | Tabs, small hover states |
| `300ms` | Standard transitions, badge and chevron movement |
| `500ms` | Hero reveal, larger hover states |
| `600ms` | Entrance animations |

Entry motion fades in and lifts content (`opacity 0 → 1`, `y 30 → 0`) with staggered delays. Interactive elements use `hover:scale-105` / `active:scale-95` for the hero CTA and `hover:-translate-y-1` for cards.

Decorative loops: the slow gradient runs `15s ease infinite`, the moving gradient `3s linear infinite`, and marquees use a `var(--duration)` linear loop. `animate-pulse` marks active status dots only.

Enable `scroll-behavior: smooth` only inside `prefers-reduced-motion: no-preference`; never animate theme changes.

## States and accessibility

- Every interactive element gets a `focus-visible` indicator. Ported primitives use `border-primary` plus `ring-1 ring-primary-container`; legacy primitives keep `ring-ring/50`, `3px`, plus `border-ring`. Form fields (`Input`, `PasswordInput`, `InputGroup`, `Select`, `Combobox`) use the thinner `ring-1` treatment; textareas (chat composer) show no focus indicator at all — no ring and no border shift.
- Invalid fields use `aria-invalid:border-destructive` and `aria-invalid:ring-destructive/20` (`/40` in dark).
- Disabled controls are `pointer-events-none opacity-50`.
- Control heights are `h-8` (xs), `h-9` (sm), `h-10` (default), `h-12` (lg and text inputs), with `size-8/9/10/12` icon variants.
- Text must keep contrast against both themes; never rely on a gradient for small body text.
- Icons are `pointer-events-none` and inherit `shrink-0`; un-sized icons default to `size-4`.

## Data visualization

Use `chart-1` through `chart-5` for generic series. Analysis results have fixed meaning: emerald is human-authored, purple is AI-generated. The comparison meter uses emerald for the human segment and purple for the AI segment with soft color-matched glows; an in-progress sweep uses `from-blue-500 via-cyan-500 to-blue-600`.

## Usage rules

1. Use semantic tokens for all surfaces, borders, and text.
2. Use `--primary` indigo sparingly as the single accent. Do not use the deprecated brand gradient or other raw palette classes in new code.
3. Keep class names static so they can be statically analyzed; compose conditional classes through `cn()`.
4. Every screen must be reviewed in both themes before it is considered done.
5. Raw palette classes and arbitrary values outside the legacy and chart exceptions above are lint errors, not style preferences.

---
name: web
description: DetectAI's web — Next.js frontend, BFF, auth, UI (services/web). Use when working anywhere in that tree — features, components, hooks, services, types/constants placement, or app routes. Reference implementations: features/upgrade (service composition), features/chat (component facades).
---

# Web

Skill bullets: checkable rules only, no rationale or narration.

## Placement

- `features/<feature>/components/` — feature UI. Props-only = presentational.
- `features/<feature>/hooks/` — React hooks (queries, mutations, lifecycle, orchestration).
- Layer root: cross-group shared only. Subfolder at ≥4 files per surface; mirror component groups where 1:1.
- Group callback aliases → that group's `types.ts`; per-hook options/returns → that group's `interfaces.ts`.
- `features/<feature>/services/` — IO only: API/SDK calls, polling, handler registries.
- `features/<feature>/utils/` — pure helpers. Side-effect helper only when shared by 2+ hooks. Pure formatting/derivations → `utils/<group>/`; stateful derivations → hooks.
- `interfaces.ts` — interfaces only. `types.ts` — type aliases only. Colocated with owning group; layer root only for cross-group shared.
- `errors.ts` — error resolvers + fallback messages. Colocated with owning group; layer root only for cross-group shared.
- `constants.ts` — shared/cross-file constants. Single-file private constants stay local.
- `app/` — route composition + metadata only. Client boundary low, inside the feature.

## Hooks

- At most one feature hook per component. >1 → facade hook in `hooks/`.
- Exempt: single trivial library hook (`useReducedMotion`, `useIsMobile`).
- Parent owns the hook; passes its return as one prop. Children props-only.
- Extract at >2–3 states, >1 effect, coordinated hooks, or derived render decisions. Else inline.
- Presentational: local UI state below threshold allowed. Never server state or domain effects.
- Component handlers live in hooks; inline closures limited to prop arg-binding.
- Leaf: one derivation — query, mutation, stream, state-mirror, cache-write, navigation, presentation. 1 state + 1 query allowed for one derived value.
- Facade: original API, cross-leaf state/effects, all wiring.
- Leaves take callbacks/refs/flags only; imports point down (facade → leaf), never up.
- Cross-leaf state in composer. Stable callbacks only, no inline arrows to children.
- Post-`await` reads via refs.
- Deps on destructured mutation fields, not mutation objects.
- Shared composer only for identical leaf sets at 2+ surfaces.
- Variants dedupe via flag; preserve asymmetries.
- Stop: trivial wrappers, 1-effect glue (composer), genericized explicit leaves.

## Components

- Presentational components receive derived handlers/booleans, not raw status to re-derive.
- Extract repeated shell/loading/error markup as feature-local components.
- Reuse existing components (e.g. landing `PricingPlans`) instead of duplicating UI per feature.
- Promote to `components/common/` only for a stable cross-feature abstraction — not merely for having two callers.

## Hygiene

- Delete zero-consumer code (grep types/constants/helpers).
- Cross-feature reuse stays in the owning feature; update imports, don't relocate shared code during a feature-scoped refactor.
- Refactor evidence: `git diff --stat` untouched consumers. Smoke async flows touched.
- Verify: `pnpm exec tsc --noEmit`, `pnpm lint`, `pnpm build`. No test script exists in `services/web`.

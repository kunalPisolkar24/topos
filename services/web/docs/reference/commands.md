# Commands

Run from `services/web/`. Scripts live in `package.json`; package manager is pinned (`packageManager: pnpm@12.14.0`). No Makefile, no Docker targets in this service.

## Lifecycle

```mermaid
graph LR
    START(["start: fresh clone"]) --> INSTALL["pnpm install"]
    INSTALL --> DEV["pnpm dev<br/>http://localhost:3000"]
    DEV --> VERIFY["pnpm lint<br/>pnpm test:run · pnpm build"]
    VERIFY --> PROD["pnpm build && pnpm start"]
    PROD --> END(["end: production server on :3000"])
    VERIFY -.->|"coverage gate"| COV["pnpm test:coverage"] --> END
```

Main line step by step: [Quick Start](../getting-started/quickstart.md).

## Scripts (`package.json`)

| Command | What it does |
|---------|--------------|
| `pnpm dev` | `next dev` on `:3000` |
| `pnpm build` | production build (`.next/`) |
| `pnpm start` | serve the production build |
| `pnpm lint` | ESLint (Next config) over the tree |
| `pnpm lint:shadcn` | ESLint with the shadcn ruleset (`eslint.shadcn.config.mjs`) |
| `pnpm test` | Vitest watch mode |
| `pnpm test:run` | Vitest one-shot — the CI/local verify command |
| `pnpm test:coverage` | one-shot + v8 coverage to `coverage/` (95% gate) |

## Verify trio (before pushing)

```sh
pnpm exec tsc --noEmit   # types (no script alias exists)
pnpm lint                # lint
pnpm test:run            # tests
pnpm build               # build
```

Test layers and coverage rules: [Testing](../guides/testing.md).

## Next

- **[Quick Start](../getting-started/quickstart.md)** — main line
- **[Testing](../guides/testing.md)** — suites, folders, coverage gate
- **[Configuration](../getting-started/configuration.md)** — env each command reads

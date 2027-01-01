# State and UI

Components render; hooks own behavior; services do IO. One feature hook per component — the parent owns it and passes derived props/handlers down.

## Where things live

| Kind | Location | Rule |
|------|----------|------|
| Presentational UI | `features/<f>/components/` | props-only; receives derived handlers/booleans, never raw status to re-derive |
| Feature behavior | `features/<f>/hooks/` | facade hook composes leaf hooks (query · mutation · stream · state-mirror · navigation) |
| IO | `features/<f>/services/` | `/api/*` fetches, polling, registries — no rendering |
| Pure helpers | `features/<f>/utils/` | formatting/derivations; a side-effectful helper only when 2+ hooks share it |
| Shapes | `features/<f>/types.ts` · `interfaces.ts` · `errors.ts` · `constants.ts` | colocated with the owning group; layer root only for cross-group |
| Shared primitives | `components/ui/` (shadcn) · `components/layout/` · `components/motion/` | promote only stable cross-feature abstractions |
| App-wide | `hooks/` · `types/` · `lib/` | genuinely app-wide only — not "used twice" |

Hook rules in one line each: parent owns the hook, children get one props object; cross-leaf state lives in the facade; callbacks stable (no inline arrows to children); post-`await` reads go through refs; >2–3 states or >1 effect means extract, else inline.

## State ownership

| Data | Owner |
|------|-------|
| Input values, dialog/dropdown visibility | component `useState` |
| Server data, caching, mutations, refetch | TanStack Query (`providers/query-provider.tsx`) |
| Initial data for a page | Server Component (`app/`) |
| Genuinely shared UI state across distant components | Zustand (`stores/` in `features/chat`; global only when truly app-wide) |
| Session | NextAuth (`providers/session-provider.tsx`) |

Never copy TanStack Query data into Zustand — one source of truth per datum.

## Choosing where state goes

```mermaid
graph TB
    START(["start: new piece of state/behavior"]) --> SERVER{"fetched or mutated<br/>server data?"}
    SERVER -->|"yes"| TQ["TanStack Query<br/>hook in features/<f>/hooks/"] --> END1(["end: query/mutation hook"])
    SERVER -->|"no"| SHARED{"shared across<br/>distant components?"}
    SHARED -->|"yes"| ZU["Zustand store<br/>features/<f>/stores/"] --> END2(["end: store + selector"])
    SHARED -->|"no"| LOCAL{"coordinates hooks/effects<br/>or browser lifecycle?"}
    LOCAL -->|"yes"| HOOK["custom hook<br/>features/<f>/hooks/"] --> END3(["end: hook owns it"])
    LOCAL -->|"no"| COMP["useState in the component"] --> END4(["end: local state"])
```

## Providers (`app/layout.tsx`)

| Provider | Supplies |
|----------|----------|
| `session-provider` | NextAuth session (`useSession`) |
| `query-provider` | TanStack Query client |
| `theme-provider` | light/dark (`next-themes`) |
| `motion-provider` | framer-motion feature set |

## See also

- [Architecture](architecture.md) — module map · [Testing](../guides/testing.md)

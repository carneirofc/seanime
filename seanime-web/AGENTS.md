# Seanime Web Agents

Seanime web is the primary UI, served in development by Rsbuild and in production as a
static build embedded into the Go binary. This doc captures the major responsibility slices
so contributors find the right entry point fast.

> This is **not** a Next.js app. Upstream migrated from Next.js to TanStack Router + Rsbuild.
> Some directory names (`src/app/`, `(main)`, `_components`) survived that migration and
> still look like the Next App Router — they are ordinary directories with no routing
> meaning. Routes live in `src/routes/`.

## At-a-glance

| Agent | Scope | Key Paths | Runtime | Typical Commands |
| --- | --- | --- | --- | --- |
| App Shell | Root render, providers, routing | `src/main.tsx`, `src/routes/`, `src/app/client-providers.tsx` | React 19, TanStack Router | `pnpm run dev` |
| Feature Modules | Domain UI, hooks, state | `src/app/(main)/**` | React 19, TanStack Query, Jotai | Co-located with features |
| API Client | Typed access to Go handlers | `src/api/**` | TypeScript (partly generated) | Regenerate via `go generate ./codegen` at repo root |
| Shared UI System | Design system, forms, primitives | `src/components/**` | Radix UI, Tailwind 4 | Consumed across features |
| State & Utils | Global atoms, helpers | `src/lib/**`, `src/app/(main)/_atoms/**` | Jotai | Imported by features |
| Validation | Schemas for untrusted input | `src/lib/validation/**` | zod 4 | See "Validation" below |
| Build Targets | Per-target env config | `.env.web`, `.env.mobile`, `rsbuild.config.ts` | Rsbuild / Rspack | `pnpm run build` |
| Testing | Unit tests | `src/**/*.test.ts` | Vitest 5 | `pnpm run test` |
| Static Assets | Icons, public files | `public/` | N/A | Served by Rsbuild |

## App Shell

- `src/main.tsx` is the entry point; `index.html` is the Rsbuild template.
- Routing is **TanStack Router, file-based** over `src/routes/`. The route tree is generated
  into `src/routeTree.gen.ts` by `@tanstack/router-plugin` during dev/build — never edit it.
- `src/app/client-providers.tsx` composes global providers; `src/app/websocket-provider.tsx`
  owns the server websocket connection.
- Page state that should survive a reload goes in the address with `useSearchParamSync`
  (`src/lib/search-param-sync.ts`).
- A media page whose entry is missing or fails to load shows `MediaEntryError` instead of redirecting.
- Whatever `_features/layout/main-layout.tsx` and `server-data-wrapper.tsx` import statically,
  directly or not, is downloaded by every page. Load the player, editors and overlays that need a
  click with `React.lazy`, and keep atoms that others read out of heavy component files.

## Feature Modules

`src/app/(main)/` holds the authenticated UI, split by domain (`manga/`, `entry/`,
`discover/`, `settings/`, …) plus shared slices in `_features/`, `_hooks/`, `_atoms/`,
`_listeners/`. Patterns:

- `*.tsx` components backed by hooks in `*.hooks.ts`.
- Shared state via Jotai atoms; server state via TanStack Query.
- Tailwind utilities for styling.

## API Client

Three layers, outermost last:

1. `src/api/client/requests.ts` — hand-written axios wrapper exposing `useServerQuery`,
   `useServerMutation`, and `buildSeaQuery`. Owns auth headers, client-id handshake, and
   error toasts. **Edit this by hand.**
2. `src/api/generated/` — emitted by the Go backend generator. **Never hand-edit.**
   `types.ts` (domain types), `endpoint.types.ts` (per-endpoint request/response),
   `endpoints.ts` (route table), `hooks_template.ts`.
3. `src/api/hooks/*.hooks.ts` — per-domain hooks features actually import.

To regenerate after a backend contract change, from the **repository root**:

```bash
go generate ./codegen
```

Run it exactly like that — never `go run ./codegen`. See
[`../codegen/README.md`](../codegen/README.md) for why, and for what the generator writes.

Commit the regenerated output in `src/api/generated/` and
`src/app/(main)/_features/plugin/generated/`. CI fails if the tree is stale.

See `../internal/AGENTS.md` for generator internals and known constraints (notably the
hand-maintained struct allowlist — a struct reachable only via a websocket event or plugin
payload will be silently missing from `types.ts` until it is added there).

## Shared UI System

- `src/components/ui/` — design primitives built on Radix UI and Tailwind.
- `src/components/shared/` — cross-feature widgets.
- There is no `src/ui/` directory.
- `IconButton` requires an `aria-label`. It is also the hover text, unless the button is inside a
  `Tooltip`; use the same words there.

### Forms

Forms use `react-hook-form` with zod through the project's own wrapper — do not wire
`useForm` up by hand:

- `src/components/ui/form/define-schema.ts` — `defineSchema(({ z, presets }) => …)`
- `src/components/ui/form/schema-presets.ts` — shared field presets
- `src/components/ui/form/zod-resolver.ts`, `form.tsx` — resolver and `<Form>` binding

## Validation

zod 4 covers two distinct jobs:

- **Form input** — via `defineSchema`, as above.
- **Untrusted runtime input** — schemas in `src/lib/validation/`, applied where external
  data enters the app: persisted `localStorage` state, websocket frames, and third-party
  plugin payloads.

Rules for the runtime schemas:

- Persisted state uses `atomWithValidatedStorage` (`src/lib/validation/storage.ts`) rather
  than jotai's `atomWithStorage`, which returns whatever was stored without checking its
  shape — a value written by an older Seanime version otherwise flows straight into state.
- Validation failures **degrade, never throw**: fall back to the default, drop the frame,
  log once in dev. A schema rejection must not blank a working screen.
- Search params in `src/routes/` end in `.catch(undefined)`, because a rejected one replaces the page with an
  error. The router parses values as JSON (`86` is a number), so coerce strings. Media IDs use
  `mediaIdParamSchema` and `getMediaIdParam` (`src/lib/validation/media-id.ts`).
- API responses are **not** runtime-validated. `requests.ts` casts the response to the
  generated type. Generated types are a compile-time contract only.

### Links and markup from extensions and sources

- Open an external URL with `openTab`, and check one with `isWebUrl` before using it as an
  `href` (`src/lib/helpers/browser.ts`). Both refuse `javascript:` and similar schemes.
- Render text from extensions and sources as text, not with `dangerouslySetInnerHTML`.

## Build Targets

- `pnpm run dev` — Rsbuild dev server with `.env.web`. `pnpm run dev:mobile` uses `.env.mobile`.
- `pnpm run build` — runs `typecheck` then `rsbuild build`, emitting to `out/`.
- `pnpm run build` at the repo root — the full build: codegen, this build, copy into `../web/`
  for Go to embed, then the server binary.
- `out/` can also be served by a separate web server in front of an API-only Go binary
  (`../deploy/README.md`, "Serving the UI separately"). Keep paths root-relative and the
  API same-origin; `out/shell/` is the OIDC login page and must stay free of app code.
- Env vars must be prefixed `SEA_` to reach the client (`loadEnv` in `rsbuild.config.ts`).

## Code Quality

- `pnpm run typecheck` (`tsgo`), `pnpm run test` (Vitest), `pnpm run lint` (Biome). CI scope for
  each is described in the root `AGENTS.md`; typecheck must stay at zero.
- Tests run in Node without a DOM. `src/vitest-setup.ts` gives each test file an empty in-memory
  `localStorage` and `sessionStorage`, the same on every Node version.
- The Biome formatter is safe to run on files you touch but is not a gate.
- House style: 4-space indent, double quotes, no semicolons. Match the surrounding code.
- Dependencies follow their latest releases, with these holds:
  - `@tanstack/react-table` stays on v8. v9 is an API rewrite of everything
    `src/components/ui/datagrid/` is built on, a file set upstream also edits. Migrate it as its
    own change, not inside a routine upgrade.
  - `hls.js` has an exact version. Play a transcoded video, seek and change the quality before
    changing it.
  - `jassub` stays on 2.5.18. Later releases import a part of the worker from `wasmWorkerUrl`,
    which `rsbuild.config.ts` would have to publish next to `jassub-worker.js`.
- `src/components/shared/resizable.tsx` adapts react-resizable-panels v4 to the props callers
  use (`direction`, `autoSaveId`, numeric sizes as percentages); v4 itself reads numbers as pixels.

## Maintaining this file

- Update when a runtime slice is added or directories are reorganised.
- Keep the codegen instructions aligned with `../internal/AGENTS.md` and `../CONTRIBUTING.md`.
- See `../DEVELOPMENT_AND_BUILD.md` for full setup and build instructions.

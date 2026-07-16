# Payment Gateway Console — Visual & Interaction Redesign

> Design spec, v2. Supersedes v1 (which proposed Tailwind v4 + shadcn/ui + ~12 new dependencies). An architecture review pass rejected that stack: for a solo-maintained, self-hosted console of 7 pages, every one of those dependencies was replaceable by the existing hand-rolled CSS-variable system, native browser capabilities, or ~100 lines of local code — and removing Tailwind eliminates the largest migration risk (preflight breaking unmigrated pages during the phased rollout). v2 keeps v1's entire visual and interaction design; only the implementation strategy changes.
>
> Code scope: `frontend/src/**` and `frontend/index.html` only. No backend, API, or proto changes. `frontend/src/api/client.ts` and `frontend/src/i18n.ts` keep their current contracts; only the UI consuming them changes.

## Context

The console (`frontend/src/pages/*.tsx` + `components/ui.tsx` + `styles.css`) is a hand-rolled React app — the header comment of `styles.css` documents the standing decision: *"Hand-rolled, no UI framework."* Functionally it is complete and correct (all 7 pages: Dashboard, Merchants, API Keys, Channels, Routing Rules, Transactions, Users), but it reads as a generic CRUD admin: every page repeats "Topbar → one big Card with an inline create form → a table below it," there is no visual hierarchy, the sidebar footer is two bare buttons (language toggle, logout) with no identity, and there is no dark mode and no drawer/dialog interaction pattern.

The goal is a full visual and interaction redesign to Stripe/Linear/Vercel-grade quality: high information density, a real design-token system, a sidebar and header with product identity, and a "Title → Description → Toolbar → Table" page structure with create/edit forms in a right-side Drawer and destructive/confirmation actions in a Dialog. All existing business logic (validation, per-channel-kind dynamic credential fields, capability ceilings, routing-rule chain building, refund flow, one-time secret reveal) carries over unchanged — only its container and skin change. That quality bar is a function of design tokens and interaction detail, not of any particular CSS technology — which is why this spec upgrades the existing hand-rolled system instead of replacing it.

## Scope of this version

**In scope:** upgraded design tokens (color incl. a hand-tuned dark set, typography, spacing, radius, shadow, focus/transition); Sidebar/Header/Layout shell rebuild; dark mode (system-preference default, manual toggle persisted); a per-file component set under `components/ui/` (Button, Badge, Table, Drawer, Dialog, Menu, EmptyState, Skeleton, Toolbar, Toast, Field/Input/Select/Checkbox/Switch, Tabs, Avatar, icons); rebuild of all 7 pages onto the new page template; Login and ErrorBoundary visual alignment; two-tier responsive behavior.

**Out of scope (explicitly):** any backend/API/proto change; a real global-search or notification backend (both are static UI placeholders); mobile-first polish (desktop-first internal console); replacing `i18n.ts` with a library; URL-addressable Drawer state. **Deferred by the scope-cut decision** (each can be added later as its own small piece of work): sidebar icon-only collapsed mode, Breadcrumb (the nav is one level deep — the header shows the current page name instead), Merchants pagination (`pageSize=100` + client-side search suffices for a self-hosted deployment), optimistic UI (all mutations are pessimistic with button/row spinners), Dashboard sparklines.

## Architecture & dependencies

**Zero new runtime dependencies.** The two build-time additions are font packages: `@fontsource-variable/inter` and `@fontsource-variable/jetbrains-mono` (font files bundled by Vite — no CDN at runtime). Everything else is local code:

- **Styling**: the existing CSS-variable token system in a rewritten `styles.css` (or split into `styles/tokens.css` + `styles/base.css` if it grows past ~600 lines). Dark mode is a second `:root.dark { … }` variable block — components never reference raw colors, only variables, so they are theme-agnostic by construction. New CSS is purely additive during the migration: unmigrated pages keep their legacy classes untouched (no preflight/reset conflicts exist in this approach, by design).
- **Class composition**: a local 3-line `cn(...parts)` helper (filter + join), as `ui.tsx`'s Button already does today. No CVA/clsx/tailwind-merge.
- **Dialog & Drawer**: native `<dialog>` via `showModal()` — focus trap, ESC handling, `::backdrop`, and top-layer rendering come from the browser. A Drawer is a `<dialog>` styled as a full-height right-side panel. Enter/exit animations use `@starting-style` + `transition-behavior: allow-discrete` as progressive enhancement; older browsers get an instant open/close, which is acceptable for an internal console.
- **Menu** (account menu, table row actions): one hand-written component (~100 lines) using the native `popover` attribute — light-dismiss and top-layer rendering (which also solves clipping inside `overflow-x: auto` table wrappers) come free; positioning is a small `getBoundingClientRect` calculation on open. ESC/click-outside are native; arrow-key navigation is a nice-to-have enhancement, not a requirement.
- **Toast**: a hand-written ~60-line toast stack (fixed-position container + context provider + timeout auto-dismiss). Success/failure feedback for all mutations; inline error banners remain inside Drawers/Dialogs for form-level validation errors, since a toast is wrong for "fix this field."
- **Icons**: the ~20 needed icons copied as SVG paths into a local `components/icons.tsx` (sourced from Lucide, ISC license, attribution comment in the file). The icon set is small and static; no icon dependency.
- **Tooltip/Avatar/Tabs**: `title=` attributes where a hint is needed; Avatar is an initials div; Tabs is two buttons + conditional render. None warrant a library.
- `frontend/src/components/ui.tsx` is retired **at the end of Phase 3**; its replacements live one-per-file under `frontend/src/components/ui/`. During Phase 2, not-yet-migrated pages keep importing legacy `ui.tsx` and the legacy `styles.css` classes, which stay in the tree (functional, visually stale inside the new shell) until Phase 3 deletes them.
- **App-level data requirement (read-only, no backend change):** the shell's account footer and header avatar display `Principal.displayName` and roles, so `App.tsx` fetches `/v1/auth/me` once after auth (today the login page calls it and discards the result) and holds the `Principal` in state. Token-based principals may carry an empty `displayName` — the shell falls back to "Administrator" (localized).
- `i18n.ts` keeps its `t(key, lang)` shape and gains keys for the new chrome (theme/language/settings/sign-out strings, page descriptions, empty-state copy). The dict's value type already requires both `en` and `zh`, which prevents missing-translation drift.

## Design tokens

- **Color**: neutral gray scale for backgrounds/borders/text; accent blue for primary actions and active nav; success green, warning orange, danger red — each with a `-soft` (background tint) and solid (foreground) pair, **defined separately for light and dark** so contrast holds in both. No large pure-black fields; the darkest dark-mode surface is a near-black (`#0a0b0d`-class) tone.
- **Typography**: Inter (variable) for all UI text — page titles use Inter at 600–650 weight with tightened letter-spacing (the v1 Space Grotesk title face was cut: one extra font family serving under ten on-screen strings doesn't earn its payload). JetBrains Mono (variable, `tabular-nums`) for money, IDs, and codes.
- **Spacing/radius**: 8px grid via the existing `--space-*` scale; cards/inputs/buttons 12px radius, Drawer/Dialog 16px.
- **Elevation & motion**: shallow two-level shadows + 1px low-opacity borders (never heavy solid borders); 150ms `transition-colors`/`transition-shadow` on hover; a visible accent `:focus-visible` ring on every interactive element.

## Layout shell

### Sidebar (fixed, ~248px)

- **Logo**: icon mark + "Payment Gateway" wordmark — bigger and more asserted than the current `brand`/`brand-sub` pair.
- **Navigation**, grouped with section labels + dividers: *Overview* (Dashboard) / *Business* (Merchants, API Keys) / *Routing* (Payment Channels, Routing Rules) / *Operations* (Transactions) / *Administration* (Users & Admin Keys). Each item: icon + label; active state is a left 2px accent bar + soft tinted background (not a solid fill); hover is a soft background transition. A trailing count-badge slot is reserved per item but not wired to data.
- **Account footer** (replaces the two bare buttons): one clickable row — initials avatar + `Principal.displayName` (fallback "Administrator") + a role badge (Platform Admin / Merchant Admin from `merchantRoles`); a small fixed line under it shows the product name, standing in for "Organization" (the backend has no Organization entity — deliberately a fixed label, not a fabricated switcher). Clicking opens the account **Menu**: Theme (Light/Dark/System), Language (EN/中文), Settings (visible but disabled — no settings page exists), Sign out (destructive style).

### Header (fixed, ~56px)

- Left: the **current page name** (replaces v1's Breadcrumb — the nav is one level deep, so a breadcrumb would always be a single segment duplicating the title; the slot can host a real breadcrumb if nesting ever appears). On narrow viewports, a hamburger button precedes it.
- Right: **Search** input placeholder (icon + "Search…" — static, no backend, no `⌘K` handling), **Notification** bell placeholder (no unread dot, no backend), **theme toggle** (sun/moon, same `useTheme()` hook as the account Menu's Theme item so they never disagree), **profile avatar** (opens the same account Menu component as the sidebar footer — one shared implementation, two placements).

## Component system

One file per component under `frontend/src/components/ui/`: `Button` (default/outline/ghost/destructive variants, built-in loading spinner), `Badge`/`StatusBadge` (success/warning/danger/neutral — enabled/disabled, sandbox/live, breaker state, payment status), `Card` (Dashboard stat tiles only — never a form container), `Table` (sticky header, row hover, `Menu`-based row-actions column instead of a row of buttons), `Drawer` (native-dialog right panel, all Create/Edit forms), `Dialog` (native dialog, confirmations / destructive actions / one-time secret reveal), `Menu`, `EmptyState` (icon + title + description + primary/secondary action), `Skeleton` (row-level shimmer, carried over), `Toolbar` (search input + filter select(s) + right-aligned primary action), `Toast`, `Tabs`, `Avatar`, and form primitives: `Field` (label + control + help/error text), `Input`, `Textarea`, `Select` (styled native select), `Checkbox`, `Switch`.

**Interaction defaults**: every mutation is pessimistic — submit buttons show a spinner while in flight, row-level toggles show a row spinner; success and failure both produce a toast. **Drawer dismissal rules** (blocking detail found in review): clicking the backdrop does **not** close a Create/Edit Drawer (too easy to lose a half-filled credential form); ESC and the explicit close button do close it. Dialogs (confirmations, secret reveal) close on backdrop click as usual.

## Page template

Every page follows this structure, replacing "Topbar → giant Card+Form → Table":

```
Page Title            (large, 600-weight, tight tracking)
Description            (one sentence, muted, explains what the page is for)
Toolbar:  [Search]  [Filter(s)]                    [Primary Action →  opens Drawer]
Data Table  (or EmptyState if no rows, or Skeleton rows while loading)
Pagination  (Transactions only — see below)
```

Create opens a Drawer via the Toolbar's primary action. Edit opens the same Drawer (pre-filled) via a row's Menu. Destructive actions (delete, revoke, refund) and one-time secret reveal always use a Dialog.

**Search, filter, and pagination data sources** (verified against `backend/api/openapi.yaml`): only `ListMerchants` and `ListPaymentIntents` accept `page`/`pageSize`; per the scope cut, real pagination ships on **Transactions only** (the one genuinely growing dataset — it also gets the server-side `status` filter the API already supports). Every other list endpoint returns the full result set; those tables render everything, and their Toolbar search/filters are client-side filtering of loaded rows.

## Per-page rebuild plan

- **Dashboard**: stat cards become a tighter 4-column strip; below it, a "recent transactions" mini-table replaces the empty welcome card.
- **Merchants**: Toolbar + Table (client-side search, no pagination); Create → Drawer. The "click to expand a Stores card below the table" becomes a Stores Drawer opened from a row action — store creation is a small inline form inside that Drawer. Deleting a merchant gains a Dialog confirmation (today it deletes with **no confirmation at all**; the uniform destructive-action rule fixes this as a side effect).
- **API Keys**: merchant filter moves into the Toolbar; Create → Drawer; one-time secret reveal → Dialog.
- **Channels** (highest logic density — port the logic as-is, do not rewrite it): the kind selector + dynamic per-kind credential form (grouped fields, capability-ceiling chip toggles, secret show/hide, "configured ✓" badges) moves into a Drawer, which tolerates the long scrolling content. Table gains clearer Health/Mode badges; the Webhook URL copy row moves to the top of the Edit Drawer.
- **Routing Rules**: chain-building form → Drawer; the table's channel-chain column renders as an arrow-connected badge sequence.
- **Transactions**: server-side status filter + real pagination in the Toolbar; "View" opens a right-side Drawer (not a centered modal) for intent detail + attempts table; Refund is Dialog-confirmed.
- **Users**: the two stacked Cards become two Tabs (Admin Users / Admin Keys) sharing one Toolbar+Table structure, each with its own Create Drawer.
- **Login / ErrorBoundary**: restyled onto the new tokens; no flow changes.

## Dark mode

`useTheme()` toggles a `dark` class on `<html>`; state is `light | dark | system`, persisted to `localStorage["paygw_theme"]`, with `system` resolving via `prefers-color-scheme` (and reacting to its change event). **Anti-flash (blocking detail):** a tiny inline script in `index.html`, executed before React mounts, reads localStorage and sets the class so the first paint is already the right theme. `:root.dark { color-scheme: dark }` makes native controls (`<select>` dropdowns, checkboxes, scrollbars, `<dialog>` backdrops) render dark without custom styling. Dark tokens are hand-tuned per surface — badge soft backgrounds, table row hover, and dialog scrims get their own dark values rather than a blanket invert.

## Responsive behavior

Two tiers (the v1 three-tier icon-collapse mode was cut):

- ≥1024px: sidebar permanently visible.
- <1024px: sidebar hidden, opened as an overlay via the Header hamburger; tables scroll horizontally inside their wrapper; Drawers go full-width.

## Reserved features (Search / Notification)

Static UI only: the Header search input and notification bell render with correct hover/focus states but are wired to nothing — no global-search or notification backend exists, and faking one would mislead. This is a deliberate, documented placeholder, not an oversight.

## Implementation phases

1. **Phase 1 — Foundation + shell + Dashboard**: rewritten tokens (light + dark), fonts, `icons.tsx`, the full `components/ui/` set, Sidebar/Header/Layout shell, `ThemeProvider`/`useTheme` + anti-flash script, Toast infrastructure, Principal fetch in `App.tsx`; Dashboard rebuilt end-to-end as the validation page.
2. **Phase 2 — All remaining pages**: Channels and Transactions first (they exercise the hardest patterns — long dynamic Drawer form, detail Drawer, server-side filter + pagination), then Merchants, API Keys, Routing Rules, Users.
3. **Phase 3 — Cleanup**: Login + ErrorBoundary restyle; delete legacy `ui.tsx` and legacy `styles.css` classes; `tsc -b`; full manual QA matrix.

Each phase leaves the app runnable and revertable. The shell is replaced exactly once (Phase 1); during Phase 2 unmigrated pages render inside the new shell with legacy styling — an accepted, low-risk intermediate state because the new CSS is purely additive.

## Risk register

| Risk | Probability | Impact | Mitigation |
| --- | --- | --- | --- |
| Native `<dialog>` animation quirks on older browsers | Medium | Low | `@starting-style` as progressive enhancement; degraded = instant open/close |
| Unsaved Drawer form lost to accidental dismiss | High | Medium | Backdrop click never closes Create/Edit Drawers (spec rule above) |
| Dark-mode first-paint flash | High | Medium | Inline pre-React script in `index.html` (spec rule above) |
| Native controls stay light in dark mode | High | Low | `color-scheme: dark` on `:root.dark` |
| Channels dynamic-form regression (highest logic density) | Medium | High | Port logic verbatim; manually exercise create/edit/credential-clear per channel kind |
| Badge soft backgrounds fail contrast in dark | Medium | Medium | Hand-tuned dark token values; QA matrix covers both themes |
| Empty `Principal.displayName` on token auth | High | Low | "Administrator" fallback (localized) |
| Hand-written Menu keyboard a11y below Radix parity | Medium | Low | ESC/light-dismiss native via `popover`; arrow-key nav as enhancement |

## Testing / verification

Manual, per phase (no existing frontend test suite to extend): `tsc -b` must pass after every phase; each rebuilt page gets a full pass — create via Drawer, edit via Drawer, destructive action via Dialog, empty state, loading skeleton — in light **and** dark mode, at desktop **and** <1024px, in `en` **and** `zh`, before the next phase starts.

## Consequences

- The console keeps its documented "hand-rolled, no UI framework" architecture while gaining a complete design system; dependency count stays at effectively zero (two build-time font packages).
- The uniform Drawer/Dialog/Toolbar pattern makes the next new page faster to build, not just prettier.
- The theme toggle and account menu deliberately appear in two places (Header, Sidebar footer) sharing one implementation — duplicated placement, not duplicated logic.
- Search and Notification stay visually present but inert until a real backend capability exists — recorded here so it is never mistaken for an oversight.
- Deferred items (sidebar collapse, breadcrumb, Merchants pagination, optimistic UI, sparklines) are each independently addable later without rework of what ships now.

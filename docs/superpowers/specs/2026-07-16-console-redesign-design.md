# Payment Gateway Console — Visual & Interaction Redesign

> Design spec, v1.
>
> Code scope: `frontend/src/**` only. No backend, API, or proto changes — this is a presentation-layer rebuild of the existing console. `frontend/src/api/client.ts` and `frontend/src/i18n.ts` keep their current data-fetching and translation contracts; only the UI consuming them changes.

## Context

The console (`frontend/src/pages/*.tsx` + `components/ui.tsx` + `styles.css`) is a hand-rolled React app — no Ant Design, Tailwind, or MUI actually installed, just custom CSS variables and a handful of primitives (`Button`, `Card`, `Topbar`, `TableWrap`, `Pill`, `Modal`, `Field`, `FormGrid`). Functionally it is complete and correct (all 7 pages: Dashboard, Merchants, API Keys, Channels, Routing Rules, Transactions, Users), but it reads as a generic CRUD admin: every page repeats "Topbar → one big Card with an inline create form → a table below it," there is no visual hierarchy, the sidebar is two plain buttons (language toggle, logout) with no identity, and there is no dark mode, no drawer/dialog pattern, no design system distinct from "default admin template."

The goal is a full visual and interaction redesign to Stripe/Linear/Vercel-grade quality: high information density, a real design system (tokens, typography, spacing, component states), a sidebar and header with actual product identity, and a "Title → Description → Toolbar → Table" page structure with create/edit forms moved into a right-side Drawer and destructive/confirmation actions into a Dialog. All existing business logic (validation, per-channel-kind dynamic credential fields, capability ceilings, routing-rule chain building, refund flow, API key one-time-secret reveal) carries over unchanged — only its container and skin change.

## Scope of this version

**In scope:** Tailwind v4 + shadcn/ui-pattern component system; new design tokens (color, type, spacing, radius, shadow); Sidebar/Header/Layout shell rebuild; dark mode with manual toggle + system-preference default; a full base component set (Button, Badge, Table, Drawer, Dialog, EmptyState, Skeleton, Toolbar, Toast, Breadcrumb, Tooltip, Avatar, DropdownMenu); rebuild of all 7 pages onto the new structure; Login and ErrorBoundary visual alignment; a workable (not pixel-perfect) responsive behavior for narrower viewports.

**Out of scope (explicitly not done here):** any backend/API/proto change; a real global-search backend or notification backend (both are static UI placeholders — see §4); a full mobile-first redesign (this is an internal admin console, desktop-first); replacing the custom `i18n.ts` dictionary with a library; introducing routing for Drawer state (Drawers are local component state, not URL-addressable) — none of these were requested and adding them would be scope creep.

## Architecture & tech stack

- **Tailwind CSS v4** via `@tailwindcss/vite` (no PostCSS config file needed). Tokens are declared as CSS variables inside a `@theme` block, colocated with a `@custom-variant dark (&:where(.dark, .dark *))` for class-based dark mode.
- **shadcn/ui component pattern**: components are copied into the repo as source (`frontend/src/components/ui/*.tsx`), built on Radix primitives (`@radix-ui/react-dialog`, `-dropdown-menu`, `-tooltip`, `-avatar`, `-tabs`) + `class-variance-authority` (variant props) + `clsx`/`tailwind-merge` (a `cn()` helper). This is not an opaque dependency — every component's source lives in the repo and is editable like the rest of the codebase.
- **New dependencies**: `tailwindcss`, `@tailwindcss/vite`, `class-variance-authority`, `clsx`, `tailwind-merge`, `lucide-react` (icons), `sonner` (toast), the three `@fontsource*` font packages (see Design tokens), plus the specific `@radix-ui/react-*` packages listed above. No state-management, routing, or data-fetching library changes — `react-router-dom` and the existing `useAsync` hook are untouched.
- `frontend/src/components/ui.tsx` (single file, ~15 primitives) is retired **at the end of Phase 4**; its replacements live one-per-file under `frontend/src/components/ui/`. All 7 page files under `frontend/src/pages/` are rewritten against the new components — but during Phases 2–3, not-yet-migrated pages keep importing the legacy `ui.tsx` and `styles.css` classes, which stay in the tree (functional, visually stale inside the new shell) until Phase 4 deletes them. `api/client.ts` and `i18n.ts` are unchanged in contract; `i18n.ts` gains new dictionary keys for the new chrome (breadcrumb labels, theme/org/settings strings) but keeps its existing `t(key, lang)` shape.
- By the end of the migration, `styles.css` is replaced by a small `styles/tokens.css` (design tokens) plus Tailwind's generated utilities; no more hand-written component classes (`.btn`, `.pill`, `.card`, etc.) — those become Tailwind-composed components instead. During the migration the legacy classes coexist with Tailwind (Tailwind's preflight is scoped-checked in Phase 1 to confirm it doesn't visually break the unmigrated pages; if it does, preflight-affected base styles get a small compat shim in `tokens.css` until Phase 4).
- **App-level data requirement (read-only, no backend change):** the shell's account footer and header avatar display `Principal.displayName` and roles, so `App.tsx` fetches `/v1/auth/me` once after auth (today the login page calls it and discards the result) and holds the `Principal` in state for the shell to consume.

## Design tokens

- **Color**: neutral gray scale (zinc/slate family) for backgrounds/borders/text; accent blue for primary actions and active nav state; success green, warning orange, danger red — each with a `-soft` (background tint) and `-solid` (foreground/icon) pair, defined separately for light and dark so contrast holds in both. No large pure-black fields; darkest surface is a near-black (`#0a0b0d`-class) tone, not `#000`.
- **Typography**: Inter for UI text/body; Space Grotesk for page titles (`h1`-level "Page Title" in the new page template) and the sidebar wordmark; JetBrains Mono (`tabular-nums`) for money amounts, IDs, and codes — same monospace usage as today, just reasserted as a token rather than an ad hoc `.mono` class. Fonts are self-hosted via `@fontsource` packages (`@fontsource-variable/inter`, `@fontsource/space-grotesk`, `@fontsource-variable/jetbrains-mono`), bundled by Vite — no Google Fonts / CDN dependency at runtime, since this is a self-hosted product.
- **Spacing/radius**: 8px grid (Tailwind's 4px-based scale used in multiples of 2). Cards/inputs/buttons: 12px radius (`rounded-xl`). Drawer/Dialog: 16px radius (`rounded-2xl`).
- **Elevation**: shallow `shadow-sm`/`shadow-md` plus a 1px low-opacity border — never a heavy solid border. Hover/focus use 150ms `transition-colors`/`transition-shadow`; focus-visible gets a visible ring (accent color) on all interactive elements for accessibility.

## Layout shell

### Sidebar (fixed, ~248px expanded / 64px icon-only collapsed)

- **Logo**: icon mark + "Payment Gateway" wordmark in Space Grotesk — bigger and more asserted than the current `brand`/`brand-sub` pair.
- **Navigation**, grouped with section labels + dividers (not a flat Ant-Design-style menu):
  - *Overview*: Dashboard
  - *Business*: Merchants, API Keys
  - *Routing*: Payment Channels, Routing Rules
  - *Operations*: Transactions
  - *Administration*: Users & Admin Keys
  - Each item: lucide icon + label, optional trailing count badge (slot reserved, not wired to data yet). Active state: left 2px accent bar + soft tinted background (not a solid color fill). Hover: soft background transition.
- **Account footer** (replaces the current two bare buttons): one clickable row — avatar (initial-based) + `Principal.displayName` + a role badge (Platform Admin / Merchant Admin, derived from `merchantRoles`); a small fixed line under it reading the product name, standing in for "Organization" (the backend has no Organization entity — only Merchant and Principal — so this is deliberately a fixed label rather than a fabricated switcher). Clicking the row opens a `DropdownMenu`: Theme (Light/Dark/System radio group), Language (EN/中文 toggle), Settings (present but disabled/no-op — no settings page exists yet, and adding one is out of scope), Sign out (destructive style).

### Header (fixed, ~56px)

- Left: **Breadcrumb**, derived from the current route (e.g. "Payment Channels", or "Merchants / Stores" for the nested view).
- Center: flexible spacer.
- Right: **Search** input placeholder (icon + "Search…" + a static `⌘K` hint — no backend, see §4), **Notification** bell icon placeholder (no unread dot, no backend), **theme toggle** icon button (sun/moon, wired to the same `useTheme()` hook as the sidebar dropdown so both stay in sync), **profile avatar** (opens the same account `DropdownMenu` component as the sidebar footer — one shared component instance, not two divergent copies).

## Component system

New components under `frontend/src/components/ui/`, each a single file: `Button` (default/outline/ghost/destructive/link variants, built-in loading spinner state), `Badge`/`StatusBadge` (success/warning/danger/neutral — used for enabled/disabled, sandbox/live, breaker state, payment status), `Card` (now used only for Dashboard stat tiles, no longer a form container), `Table` (sticky header, row hover, a `DropdownMenu`-based row-actions column instead of a row of buttons), `Drawer` (right-side slide-out, for all Create/Edit forms — the shadcn "Sheet" pattern built on `@radix-ui/react-dialog`; Radix has no dedicated drawer primitive and we do not add `vaul`), `Dialog` (confirmations, destructive actions, one-time secret reveal), `EmptyState` (icon + title + description + primary/secondary action), `Skeleton` (row-level loading placeholder), `Toolbar` (search input + filter dropdown(s) + right-aligned primary action button), `Toast` (via `sonner`, replacing the static `ErrorBanner` for success/failure feedback — inline `ErrorBanner`-style messages remain inside Drawers/Dialogs for form-level validation errors, since a toast is wrong for "fix this field"), `Breadcrumb`, `Tooltip`, `Avatar`, `DropdownMenu`, `Tabs`, `Pagination`, and the form primitives the Drawer forms are built from: `Input`, `Textarea`, `Select` (styled native select — the dynamic credential fields and filters use it heavily; a Radix select is not worth the weight here), `Checkbox`, `Switch` (for enable/disable toggles), and `Label`/`Field` (label + control + help/error text wrapper, replacing the old `Field`/`FormGrid`).

**Interaction defaults**: every mutation gives feedback — success/failure toasts on all create/edit/delete/revoke/refund actions. Enable/disable toggles (merchant, channel) update **optimistically**: the switch flips immediately, the API call runs in the background, and on failure the switch reverts with an error toast. All other mutations (create, edit, delete) stay pessimistic (spinner on the submit button, refresh on success) — optimistic creates/deletes aren't worth the rollback complexity here.

## Page template

Every page follows this structure, replacing today's "Topbar → giant Card+Form → Table":

```
Page Title            (Space Grotesk, large)
Description            (one sentence, muted, explains what the page is for)
Toolbar:  [Search]  [Filter(s)]                    [Primary Action →  opens Drawer]
Data Table  (or EmptyState if no rows, or Skeleton rows while loading)
Pagination  (only where the API paginates — see below)
```

Create always opens a Drawer via the Toolbar's primary action button. Edit always opens the same Drawer (pre-filled) via a row's `DropdownMenu`. Destructive/irreversible actions (delete, revoke) and one-time secret reveal (API key / admin key secrets) always use a `Dialog`, never a Drawer.

**Search, filter, and pagination data sources** (verified against `backend/api/openapi.yaml`): only `ListMerchants` and `ListPaymentIntents` accept `page`/`pageSize`, so real pagination exists on exactly two pages — Merchants and Transactions. All other list endpoints (channels, routing rules, API keys, users, admin keys) return the full result set, and their tables render everything with no pagination row. The Toolbar's search box and filters are **client-side** filtering of already-loaded rows — with one exception: the Transactions status filter is passed server-side (`ListPaymentIntents` accepts a `status` query parameter), because that page is the only one whose dataset is genuinely larger than one fetch.

## Per-page rebuild plan

- **Dashboard**: stat cards become a tighter 4-column strip; below it, a small "recent transactions" table replaces the empty welcome card, raising information density immediately on load.
- **Merchants**: Toolbar + Table (with real pagination — the API supports it); Create Merchant → Drawer. The current "click a merchant to expand a Stores card below the table" becomes a dedicated Stores Drawer (or a Tab inside the same Drawer) opened from a row action — store creation stays a small inline form inside that Drawer, not a separate nested Drawer (the sub-feature is too small to warrant its own container). Deleting a merchant gains a Dialog confirmation (today it deletes with no confirmation at all — the uniform "destructive actions confirm via Dialog" rule fixes this as a side effect).
- **API Keys**: the merchant filter dropdown moves into the Toolbar's Filter slot; Create → Drawer; one-time secret reveal → Dialog (unchanged behavior).
- **Channels** (highest complexity): the kind selector + dynamic per-kind credential form (grouped fields, capability-ceiling chip toggles, secret show/hide, "configured ✓" badges) moves as-is into a Drawer, which tolerates the long scrolling content better than a centered Modal ever did. Table gains clearer Health/Mode badges. Webhook URL copy row moves to the top of the Edit drawer.
- **Routing Rules**: the channel-chain multi-select + priority form moves into a Drawer; the table's channel-chain column renders as an arrow-connected badge sequence to visually reinforce "this is a fallback chain."
- **Transactions**: Toolbar gains a server-side status filter, and the table gains real pagination (the API supports both — see the page-template section); "View" now opens a right-side Drawer (not today's centered Modal) for the intent detail + attempts table, since that content is long; Refund becomes a Dialog-confirmed action.
- **Users**: the two stacked Cards (Admin Users, Admin Keys) become two Tabs sharing one Toolbar+Table structure, each with its own Create Drawer.
- **Login**: visually restyled onto the new tokens (fonts, colors, radius) with no change to its auth flow.
- **ErrorBoundary**: visually restyled onto the new tokens.

## Dark mode

A `useTheme()` hook toggles a `dark` class on `<html>`. On first load: read `localStorage["paygw_theme"]`; if absent, fall back to `prefers-color-scheme`. Both the Header's sun/moon icon button and the account `DropdownMenu`'s Theme radio group call the same hook, so they can never disagree. Dark-mode tokens are hand-tuned per surface (not a blanket invert) — this matters most for badge "soft" backgrounds, table row hover, and Drawer/Dialog scrims, which need separate light/dark values to keep contrast correct.

## Responsive behavior

This is a desktop-first internal admin console; the bar is "usable," not "mobile-first polish":

- ≥1024px: sidebar permanently expanded.
- 768–1024px: sidebar auto-collapses to icon-only (manually re-expandable as an overlay).
- <768px: sidebar becomes an overlay Drawer triggered by a hamburger button in the Header; tables scroll horizontally rather than reflowing into cards (keeps this rebuild's scope bounded); Drawers become full-width.

## Reserved features (Search / Notification)

Per explicit decision, these are **static UI only** in this version: the Header search input and the notification bell render with correct visual states (hover, focus, placeholder, keyboard-shortcut hint) but are not wired to any data source — there is no global-search or notification backend to call, and faking one would be misleading. Wiring them up is a future, separately-scoped piece of work if a real backend capability appears.

## Implementation phases

1. **Phase 1 — Foundation**: install Tailwind v4 + shadcn-pattern dependencies; build tokens, fonts, the full base component set, Sidebar+Header+Layout shell, `ThemeProvider`/`useTheme`, Toast infrastructure. Rebuild **Dashboard** end-to-end on the new system to validate tokens, dark mode, and shell interactions all work together before touching the rest.
2. **Phase 2 — High-complexity pages**: Channels and Transactions — these two exercise the hardest patterns (long Drawer forms with dynamic fields, filterable Toolbar, detail Drawer with a nested table) and validate them before the remaining pages copy the pattern.
3. **Phase 3 — Remaining pages**: Merchants (incl. Stores sub-view), API Keys, Routing Rules, Users (Tab split).
4. **Phase 4 — Cleanup**: Login and ErrorBoundary visual alignment; delete the now-dead `styles.css` component classes and `components/ui.tsx`; run `tsc -b` and manually exercise every page's create/edit/delete/refund flow end to end.

Each phase leaves the app in a runnable, revertable state. The shell is replaced exactly once (Phase 1), so old and new *shells* never coexist — but during Phases 2–3 the not-yet-migrated pages render inside the new shell with their legacy styling, which is the accepted intermediate state; the legacy `ui.tsx`/`styles.css` they depend on is only deleted in Phase 4, after the last page migrates.

## Testing / verification

No backend changes means no new automated test surface on that side. Frontend verification is manual (per project convention — no existing frontend test suite to extend) and per-phase: `tsc -b` must pass after every phase; each rebuilt page gets a manual pass through its full CRUD flow (create via Drawer, edit via Drawer, destructive action via Dialog, empty state with zero rows, loading skeleton on slow network) in both light and dark mode, at both desktop and the 768px breakpoint, in both `en` and `zh` languages, before moving to the next phase.

## Consequences

- The console gains a real, self-contained design system (not a black-box UI kit) that future pages can extend consistently.
- Every page's create/edit interaction pattern becomes uniform, which will make the *next* new page (whatever domain feature comes after this) faster to build, not just prettier.
- Two chrome components (theme toggle, account menu) intentionally exist in two places (Header, Sidebar footer) sharing one implementation — this is a deliberate small duplication of *placement*, not of *logic*.
- Search and Notification remain visually present but functionally inert until a real backend capability exists — this is flagged in-repo (via this spec) so it is never mistaken for an oversight later.

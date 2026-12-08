# Frontend

React SPA served by the Go backend under a strict nonce-based CSP. Shared UI lives in the `@goweb/ui` workspace package (`packages/ui`); the app is the workspace root.

## Styling

- Style with Tailwind utilities on the design tokens: `bg-background`, `text-muted-foreground`, `border-border`, `bg-primary`, `rounded-lg`. Tokens are defined in `packages/ui/src/theme.css`.
- Retheme an app by overriding the token variables (`--primary`, `--radius`, …) on `:root` in `src/index.css`. Every component follows.
- Literal colors live only in token definitions and third-party brand marks (`[#1877f2]`).
- Surfaces floating over the page (cards, bars, popups) use the `glass` utility with a translucent token background: `glass bg-card`, or `<Card>`.
- Pass overrides through `className`; components merge them with `cn` from `@goweb/ui`, so a later class wins over a conflicting default.
- Dark mode follows the system through `light-dark()` in the tokens. Token utilities already adapt, so `dark:` variants are rarely needed.
- Keep all styling in class names compiled at build time. Runtime-injected `<style>` tags and CSS-in-JS libraries are blocked by the CSP.

## `@goweb/ui`

- Generic, reusable building blocks go in `packages/ui` and are exported from `src/index.ts`. App-specific screens and data stay in `src/`.
- Interactive widgets (menu, dialog, popover, select, tooltip, tabs) are built in `packages/ui` on Base UI, then imported from `@goweb/ui`. Base UI handles focus, keyboard and ARIA; style its states with data attributes (`data-highlighted:`, `data-open:`, `data-disabled:`).
- The package ships TypeScript source and must stay self-contained so it can be extracted and published later.

## Done

`pnpm lint` and `pnpm build` both pass. The lint config enforces the security rules (no raw HTML injection, no `eval`, requests only through `src/api/client.ts`) and the package boundaries.

---
paths:
  - "webui/html/**"
---
# Frontend UI

## Tokens and spacing
- Take sizes from the tokens in `:root` of `styles.css`: `--space-1..7` (4, 8, 12, 16, 24, 32, 48px), `--text-xs..xl`, `--radius-sm/md/lg` and the color variables. Do not add new literal sizes or colors for something a token covers.
- The page side margin is `--gutter` (40px desktop, 24px up to 950px, 16px up to 540px). Sections do not add their own side padding.
- Text is never smaller than `--text-xs` (12px).
- Use only the three existing breakpoints: 950px, 770px (navigation moves to the bottom) and 540px (phone).

## Components
- Every screen is a `main > section` that starts with `.heading` containing its `h1`; actions for the screen go inside the same `.heading`.
- Reuse the shared classes: `.action` (primary button), `.outline` (secondary), `.plain` (dialog text button), `.all` (text link), `.list` (rows), `.panel` (settings card), `.book-detail` (secondary text).
- Style list rows as `.list>a`, never `.list a`: lists also hold article content with its own links.
- Use `<a>` to navigate and `<button>` to act. A control that expands content sets `aria-expanded`.
- A button label that is hidden on phones goes in `<span class="label">`, so it stays available to screen readers.
- Icons are `data-icon` names drawn from the `icons` map in `app.js`.

## Mobile and accessibility
- Interactive elements are at least `--tap` (44px) in both directions. Links inside running text are the exception.
- Inputs, selects and textareas keep 16px text; smaller text makes iOS zoom in.
- Anything fixed to the bottom on phones clears `--nav-height`, which includes the safe area.
- Reading controls (`.tools`, `.pdf-controls`) are sticky. Keep them in reach in any new reader.
- Mark the current link with `markCurrent()`, which sets both the class and `aria-current`.
- Status messages go in an element with `role="status"`, errors in a dialog with `role="alert"`.
- No page may scroll sideways at 320px. Wide content scrolls inside its own container.

## JavaScript
- Plain ES modules, with no framework, bundler or npm dependency. Third-party code is vendored under `static/` with its license.
- Build DOM with `createElement` and `textContent`. Use `innerHTML` only for a body that the server has already sanitized, with a comment saying so.
- The CSP blocks inline scripts, inline styles and `data:` images. Put images in `static/`, and set dynamic styles through the CSSOM.
- After each `await` in a screen loader, compare `generation` and stop if the user has navigated away.
- A new static file must be covered by the `go:embed` line in `webui/html/main.go` and allowed in `.dockerignore`.
- Interface text is Brazilian Portuguese. Format dates and numbers with `pt-BR`.

# Prompt: put the logo in the code

Written 2 Dec 2026, after the logo was chosen (`docs/decisions.md`, 2 Dec). Give it to a Claude Code
session that starts in `archdoc-platform`, with `../archdoc` beside it and the Dev Container window
open. Everything below the line is the prompt.

---

Put archdoc's logo in the code: the magenta tile in the browser tab, and the header lockup top-left
of every bar. The files and their rules exist already. This is wiring them in, in both repositories.

## Read first
1. `CLAUDE.md`, then `WORKSPACE.md` §1–§2. The hard rules apply:
   - The engine (`../archdoc`) is public. Nothing confidential goes into it: not the GitHub App, not
     the hosted platform's setup, not pricing.
   - Private depends on public, never the reverse.
   - Work on `develop` in both repositories. Never force-push. Push nothing until I say "push".
   - Run commands in the Dev Container, through `task`.
   - Announce every file before writing it, as `-> path — [what]`.
2. **`../archdoc/docs/brand.md`, the whole page.** It is the spec for this work: the two marks,
   where each file goes, and how each follows the theme.
3. **`../archdoc/web/brand/`**, the files. The SVGs are the sources and the PNGs are renders of
   them. Don't redraw or edit any of them. If one looks wrong, stop and tell me.
4. `docs/decisions.md`, the entry of 2 Dec: why the tab is magenta, and why the dark head is
   `#C4739B`.
5. The design, if you want to see it: the canvas's *Brand Kit* page, at
   https://claude.ai/artifact/NegMAjEcWMkh7N7X6oRZJQ. The lockup also appears in every top bar of
   `design/Nav F - Sections.dc.html`, `design/Accounts.dc.html` and `design/Enhance with AI.dc.html`.
   To view them: `python3 -m http.server 8090 --directory design`. It needs the internet, for React.

## Where things are today
- **The favicon.** It is two linked squares, inlined as a data URI. Replace it in all three places:
  - `../archdoc/web/host/index.html` (the app: local, and the published site)
  - `web/index.html` (the platform)
  - `../archdoc-website`, if that repository is beside you
- **The wordmark.** It is the bare word `archdoc`, in a `.brand-mark` element:
  - `../archdoc/web/app/src/shell/TopBar.tsx` ~131, a `<button>` that goes home
  - `../archdoc/web/app/src/shell/WebsiteBar.tsx` ~16, a `<button>` that goes to Start
  - `web/src/accounts/ui.tsx` ~128 (`AuthPage`) and ~144 (the signed-in shell), an `<a href="/">`,
    with `.acc-brand` in `web/src/accounts/accounts.css` ~12
- **`.brand-mark` is styled twice** in `../archdoc/web/app/src/styles/shell.css`, at ~56 and ~659.
  The second wins. Merge them into one.
- **The tokens.** `../archdoc/web/app/src/styles/tokens.css` defines `--ink` and `--accent`. Their
  dark values are set for both the system setting (`prefers-color-scheme`) and the theme button
  (`[data-theme='dark']`).
- **Emails are plain text** (`internal/mail/mail.go`, `Compose`, `Content-Type: text/plain`).
- **Engine static files.** The engine builds with Vite `base: './'` (`../archdoc/web/host/vite.config.ts`).
  `internal/serve/serve.go` (~947) serves any path that isn't a file as the app itself. It finds
  `assets/…` from deeper paths such as `/repos/{name}`, but nothing else.
  - So a file in Vite's `public/` would be found at `/` but not under `/repos/{name}`, nor in a
    site published under a subpath.
  - Let Vite take the files into `assets/`: refer to them from `index.html` by relative paths, and
    Vite hashes them and rewrites the links. Or inline them where they are small.

## 1. The tab, in both repositories
- **The SVG favicon.** Use `favicon.svg`. Keep its `<style>` with `prefers-color-scheme`: that is
  what makes the tile lighter on a dark tab bar. It follows the browser's theme on purpose, and is
  never wired to archdoc's theme button.
  - It is 407 bytes. Inlining it as a data URI, as today, is fine. If you inline it, keep the
    `<style>` and percent-encode it properly.
  - Do not ship one SVG per theme.
- **The PNG fallback.** Add `favicon-32.png` as `<link rel="icon" type="image/png" sizes="32x32">`,
  placed after the SVG link, for Safari.
- **The phone icon.** Add `apple-touch-icon.png` as `<link rel="apple-touch-icon" sizes="180x180">`.
- **Check that the icons load**, with no 404 and the app still served:
  - at `/`;
  - on a deep page (`/repos/{name}/…`, a system's page);
  - in an `archdoc export --site` output opened under a subpath;
  - in the platform.
- **The platform takes the engine's files.** It already reaches the engine:
  - `web/package.json` has `@archdoc/app` as `file:../../archdoc/web/app`;
  - `web/vite.config.ts` allows `../../archdoc/web`.

  So take the three files from `../../archdoc/web/brand` the same way, and don't copy them. Only if
  Vite refuses a path outside the root in `index.html`: import them from a module, or copy them
  into `web/` with a comment naming the source and a test that fails when the copies differ.

## 2. The header lockup, in all four bars
Build it once in the engine, as a component of its own, exported like `ThemeButton`. Use it in
`TopBar`, in `WebsiteBar`, and from the platform's `ui.tsx`.

It is text and CSS, never an image:

```html
<span class="brand-lockup" aria-hidden="true">
  <span class="brand-word">archdoc</span><span class="brand-rule"></span><span class="brand-head"></span>
</span>
```

Its CSS (sizes from `docs/brand.md` and the branding sheet §03):

```css
.brand-lockup { position: relative; display: inline-flex; flex-direction: column; padding-bottom: 5px; }
.brand-word   { font: 500 17px/1 var(--font-mono); color: var(--ink); letter-spacing: 0; }
.brand-rule   { height: 1px; margin-top: 5px; background: var(--ink); opacity: .85; }
.brand-head   { position: absolute; bottom: 0; left: calc((100% - 1.5px) * 5 / 7);
                width: 1.5px; height: 11px; background: var(--accent); }
```

- **Keep what each bar's element does.** It is still the `<button>` that goes home, or the `<a>`, with
  its accessible name "archdoc". Put `aria-label="archdoc"` on the button or link, and
  `aria-hidden` on the drawing inside. Tests that find it by that name must keep passing.
- **The type is 17px**, as the sheet's header size, up from the bare wordmark's 14px.
  - Check that the bar's height doesn't change.
  - Check that the breadcrumb still lines up on its centre.
  - Check that nothing wraps at phone width. If the bar has no room at 390px, keep the lockup and
    let the breadcrumb shorten, as it does today.
- **No letter-spacing on the wordmark.** The sheet forbids spacing it. The current `-0.02em` goes.
- **The theme.** `--ink` and `--accent` already change for dark, from both the system and the button.
  Add nothing per theme. In dark, the head comes out `#C4739B` at 5.0 : 1, and the letters
  `#E3E6E5` at 13 : 1.
- **Focus.** The button's focus ring must surround the whole lockup.
- **The sign-in page** (`AuthPage`) keeps the same header lockup in its bar. Don't add a second,
  larger lockup unless I ask.

## 3. The README (engine)
Put the lockup at the top of `../archdoc/README.md`, above `# ArchDoc`, in a `<picture>`, so GitHub
shows the right version for the reader's theme:

```html
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="web/brand/lockup-dark.svg">
  <img alt="archdoc" src="web/brand/lockup-light.svg" height="64">
</picture>
```

Keep the `# ArchDoc` heading and the first line as they are.

## 4. Things you do not do: list them for me at the end
- **Upload by hand.** I'll upload these:
  - `icon-square-512.png` as the GitHub App's logo, with a badge background of `#A31F62`;
  - `icon-square-512.png` as the account or organisation picture;
  - `social-preview.png` as the repository's social preview (Settings → General).

  Say where each setting is.
- **A web manifest** (`icon-192/512`, `icon-square-512` as `maskable`) is for when the app is
  installable. Don't add it now.
- **The email header.** `email-header@2x.png` needs HTML email, and the emails are plain text. Ask me
  before changing `internal/mail`. If I agree, use a `multipart/alternative` message: the text part
  unchanged, and an HTML part with the image on a white panel, `width="113" height="53"`, alt
  "archdoc". Tests would cover both parts.
- **The link preview.** `og-image.png` is for the website's `og:image`. Never put it on a published
  site: its pages are about the reader's project.
- **Never inside the reader's project.** Never put the mark in a diagram, a legend, an exported SVG,
  or the generated Markdown.

## Checking and finishing
- **Engine:** `npm run build` in `web/`, the app's tests, and the Go tests (`internal/serve`, for the
  files).
- **Platform:** `task web-check`, then `task test`.
- **Contrast**, measured in the browser, not assumed: a Playwright check that reads the computed
  colours of `.brand-word` and `.brand-head` against the bar's background.
  - Light: letters 16 : 1 and head 7.0 : 1.
  - Dark: letters 13 : 1 and head 5.0 : 1.
  - Do it both ways: with `[data-theme]` set by the button, and with `prefers-color-scheme: dark`
    and no attribute.
- **Screenshots** at 2×, desktop and 390px, light and dark, of:
  - the app's bar;
  - the website bar;
  - an account page;
  - the sign-in page.

  Compare them with the Brand Kit page's section 02.
- **The tab:** check the favicon in a light and a dark Chromium (`colorScheme` in the context).
- **Commit** on `develop`, the engine first. Then the platform. If the platform's copy of the engine
  moves, add an "Engine pin: …" commit, as the earlier ones did.
- Push nothing until I say "push".
- **At the end:** list what you changed, the screenshots, the contrast numbers, the by-hand uploads
  from section 4, and anything you couldn't build as written, with the reason.

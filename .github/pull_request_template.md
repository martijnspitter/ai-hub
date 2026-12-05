<!-- Title: a Conventional Commit (feat:, fix:, docs: …); merges are squash-only and the title becomes the commit. -->

## What and why

<!-- A few lines. -->

Closes #<issue number>

<!-- Roadmap: update docs/ROADMAP.md in this PR, or write a line "Roadmap", a colon, "no change" and the reason in parentheses. -->

## Web feature checklist

<!-- Only for changes in apps/web. Delete the section otherwise. Details: apps/web/AGENTS.md "Feature checklist". -->

- [ ] Place: the route is in the IA doc's list of places (`docs/design/05-information-architecture.md`)
- [ ] Actions and keys: every intent is an action (command centre, `?` help); `make gen-actions` run
- [ ] States: empty, loading and error are designed
- [ ] i18n: no literal UI text, copy in `core/i18n/en.ts`
- [ ] Themes: checked in light, dark and high contrast (CI preview artifact, `make preview PR=<n>`)
- [ ] Workshop: new shared components and their states are in `/workshop`
- [ ] Tests: Vitest for logic, Playwright for views

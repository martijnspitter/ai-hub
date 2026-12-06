# Narrow screens: the phone prototype (issue #292, step 1)

**Status: approved by the owner (Dec 6, 2026) with all seven recommendations; built in #292** (`docs/design/04-design-language.md` §10a is normative). This prototype stays as the reference for the look.

Why: the owner answers asks and approvals from his phone, but the web shell has no narrow layout (no breakpoints, a fixed 232px sidebar, the thread side panel always on). This is the [Quiet](../quiet/README.md) direction carried to 390×844: same tokens, hairlines, hexagon agents and blocks-not-bubbles, with a different shell.

Open `index.html` in a browser at 390×844 (devtools device mode). Tap to move; `t` toggles the theme, `Esc` goes to the inbox. Jump with `#inbox`, `#ask`, `#answered`, `#thread`, `#reply`, `#drawer`, `#sheet`, `#command`, and the theme with `?theme=dark` or `?theme=hc` (high contrast), for example `index.html#ask?theme=dark`. System fonts, no build, no dependencies. Regenerate the screenshots with `make concept-shots`.

## The path that matters

| Screen | Light | Dark | What it shows |
|---|---|---|---|
| Inbox | ![](inbox-light.png) | ![](inbox-dark.png) | The landing screen on a phone. 64px rows, the whole row is the target, an ask has an amber rule and an `ask` pill (not colour alone). `☰` shows the unread count. |
| Ask | ![](ask-light.png) | ![](ask-dark.png) | The card *is* the page. Full-width 44px buttons, primary first, one tap answers. |
| Ask, answered | ![](answered-light.png) | ![](answered-dark.png) | Confirmation in place with an Undo; the way back is the inbox. |
| Thread | ![](thread-light.png) | ![](thread-dark.png) | Blocks keep their unit-colour rule; code scrolls sideways inside its block, the page never does. `ⓘ` opens the sheet. |
| Reply, keyboard up | ![](reply-light.png) | ![](reply-dark.png) | The composer sits directly above the keyboard (`visualViewport` in the build), 16px text so iOS does not zoom, `↑` sends. |
| Drawer | ![](drawer-light.png) | ![](drawer-dark.png) | The sidebar, unchanged in content, 300px over a scrim; ≥ 44px rows. |
| Thread panel as a sheet | ![](sheet-light.png) | ![](sheet-dark.png) | 78% high bottom sheet, **Summary first** (#302, #364, #356), then People, Session, Log as segments. |
| Command centre | ![](command-light.png) | ![](command-dark.png) | Full screen; rows are 48px; key caps shown only when a keyboard is attached. |

High contrast: [inbox](inbox-hc.png), [ask](ask-hc.png), [thread](thread-hc.png).

## Rules the prototype follows
- Touch targets ≥ 44×44px (icon buttons, rows, segments, buttons). Controls closer than 8px apart are avoided.
- Nothing is hover-only: row actions are visible buttons or inside the open page, never revealed by hover. Keyboard shortcuts stay, but are never the only way.
- State is never colour alone: pill text, the `AGENT` badge and hexagon, the amber rule plus the `ask` pill.
- Base text 15px (13px on desktop); inputs 16px. Safe-area inset below the composer.
- Motion (drawer, sheet) is 220–240ms and off under `prefers-reduced-motion`.

## The choices (decided)
The owner took each recommendation.

1. **Drawer: open from the `☰` button only, or also swipe from the left edge?** Recommend **button only** for v1. Edge swipes collide with the browser's and iOS's back gesture, and the prototype's button is always visible. Add the swipe later if it is missed.
2. **A bottom tab bar (Inbox, Work, Threads, Me)?** Recommend **no tab bar**: the inbox is the landing screen, the drawer holds the rest, and a bar would take 56px from every thread and sit under the keyboard. Revisit if the drawer feels one tap too deep.
3. **Landing screen on a phone: Inbox or Work in progress?** Recommend **Inbox** (asks are the reason for the phone layout); a setting could switch it later.
4. **Thread panel as a sheet: dismiss by tapping the scrim, the ✕, and dragging the grabber down, or buttons only?** Recommend **all three**; dragging a sheet is the learned gesture and the buttons stay for accessibility.
5. **Answering an ask: one tap with Undo (shown), or a confirm step?** Recommend **one tap with Undo for the reversible wake asks**, and a confirm step only for asks the server marks irreversible.
6. **Breakpoint: 768px as one cut, or also a tablet step (768–1024: sidebar collapses to the rail, panel stays a sheet)?** Recommend **one cut at 768px** for the first build; the 1024 step comes with the rail work if wanted.
7. **What may stay plain on a phone (settings, the workshop, the profile's long lists)?** Recommend **yes**: a single column of the desktop page, not redesigned, until used.

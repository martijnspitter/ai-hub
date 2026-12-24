# AI Hub: the design language (web)

> **Design note.** Decisions live in [`docs/adr/`](../adr/README.md) ([ADR-0033](../adr/0033-design-system-foundations.md):
> Linear-like, Base UI, generated themes, keyboard first); where this note and an ADR disagree, the ADR wins. This is
> how the direction the owner picked (**Quiet**, [`concepts/quiet/`](concepts/quiet/README.md)) is built (#214, first half:
> tokens, themes, type and icons, this document; second half: the component library, the workshop and keyboard selection, §11). Screenshots:
> [`docs/screenshots/214-*.png`](../screenshots/).

## 1. Principles

1. **Calm, neutral, dense.** Hierarchy comes from greys, hairlines and elevation, not colour. One accent (indigo) is used
   only for state and focus (the focused field, the item that needs you, a running session), never as decoration.
2. **Text and code first.** A thread is a workspace, not a chat window ([03](03-thread-ui.md)): blocks not bubbles, running
   text, code, tables and diagrams at full width (#398).
3. **Agents are always recognisable** and never pass as people (§9).
4. **Keyboard first.** Every action has an id, a label and, where it makes sense, a key; the command centre (`⌘K`)
   and the keyboard help (`?`) list them all ([actions.md](actions.md)). A button never does something a key can't.
5. **Never colour alone.** Shape, words and position carry meaning; colour adds to it. Every text pair passes WCAG AA, in
   every theme, by construction (§4).
6. **Quiet by default, loud on purpose.** Motion, shadows and saturated colour are rare, so that when something moves or
   glows it is worth looking at.

## 2. Tokens: three layers

Source of truth: [`apps/web/src/shared/design/tokens.json`](../../apps/web/src/shared/design/tokens.json) (W3C DTCG
2025.10: `$type`, `$value`, `{references}`). `make gen-tokens` turns it, and the theme generator, into
`apps/web/src/app/tokens.generated.css`, which `styles.css` imports into Tailwind 4's `@theme`; a test fails while the
committed file is stale. Never edit the generated file.

| Layer | What | Examples | Who may use it |
|---|---|---|---|
| **Primitive** | raw scales and the three theme inputs | `font.size.sm`, `radius.md`, `duration.base`, `color.base`, `color.accent`, `contrast.high` | semantic and component tokens (and Tailwind's own scale utilities) |
| **Semantic** | what components use; what changes per theme | `bg-surface`, `text-ink`, `border-line`, `bg-selected`, `rounded-control`, `shadow-overlay` | components and views |
| **Component** | only where one component needs its own knob | `--size-sidebar`, `--color-sidebar`, `--size-side-panel` | that component |

Rules: components use semantic names only (`bg-surface`, never `bg-white` or an `oklch()` literal); a new value starts as
a primitive, gets a semantic name when two places need it, and a component token only if a single component does.
Colours are not listed in the JSON beyond the inputs: the generator writes one set per theme (§4).

## 3. Themes and the preference

Three themes ship: **light**, **dark** and **high contrast** (dark polarity, pure black canvas, maximum contrast). `system`
is not a theme but a preference: it leaves `data-theme` off `<html>` and follows `prefers-color-scheme` between light
and dark. The choice is kept **per browser** (`localStorage`, key `ai-hub:theme`), not per account, so the login screen
wears it too; an inline script in `index.html` applies it before the first paint (no flash of the wrong theme).

It is an action like any other (ADR-0033, #220): `theme.set` (context: `preference`) creates `set_theme`, `theme.cycle`
(`g t`) creates `cycle_theme`: system → light → dark → high contrast → system. The sidebar's theme picker and the key run
the same actions through the command bus (`features/theme`).

## 4. Colour: the generator

`src/shared/design/theme-generator.ts` makes one theme from three inputs, in **OKLCH** (perceptually even, so equal
lightness steps look equal):

| Input | Meaning |
|---|---|
| **base** | hue and chroma that tint every neutral: canvas, surfaces, lines, text |
| **accent** | the one colour for state and focus; its lightness is *moved* until the pairs it appears in pass |
| **contrast** | 0 soft, 0.5 standard, 1 maximum: widens the surface ladder and raises every contrast target |

**Surface ladder** (light, standard contrast; dark mirrors it): `canvas` (the sidebar sits on it) → `surface` (the inset
main area, cards, dialogs) → `panel` (the side panel, a hair off the surface) → `surface-sunken` (code, key caps) →
`hover` → `selected`; hairlines `line` and `line-soft`. Elevation is the ladder plus `shadow-panel` (cards) and
`shadow-overlay` (dialogs, command centre) over a `scrim`.

**Contrast is solved, not hoped for.** Every text role is found by walking lightness from the background's end of the
scale until it meets its target against *every surface it can sit on*: `ink` (≥12:1), `ink-muted` (≥4.6:1), `accent`
and `accent-strong` (text on the quiet surfaces, and `accent-ink` on the fill), `success`/`warning`/`danger` (on the
surfaces and their own `-soft` tint), the code tokens (on the code background and on the tinted rows of a diff), the diff
roles (`diff-added`/`-removed` row tints, `-gutter` a step stronger, `-ink` for signs and counts on both, `diff-number` for
line numbers; #443), the unit colours (initials at 4.5:1; the
rule and hexagon at 3:1 against the page), `focus` (≥3:1). High contrast adds up to 2.6 and makes `line` 3:1. Chroma is
reduced until the colour is inside sRGB, and the check runs on the exact rounded value written to the CSS.
`__tests__/theme-generator.test.ts` asserts AA for all three themes and for a matrix of other bases, accents and
contrasts, so a new accent can't ship an unreadable theme.

**A diff never leans on colour** (#443, `docs/design/diff-view.md` §5): an added or removed line is a tint *and* a `+`/`−`
in the gutter, and in high contrast (where the tints are nearly black) a solid left bar for added and a dashed one for removed
(`styles.css`, `data-diff-line`).

Not done yet: a user-chosen base/accent (the generator takes any; the picker comes with settings), and mapping
`prefers-contrast: more` to the high-contrast theme.

## 5. Typography

- **Inter** (variable, SIL OFL 1.1) for text and **JetBrains Mono** (variable, OFL 1.1) for code, self-hosted from the
  `@fontsource-variable` packages: vite hashes and serves the files from the hub's own origin, so no request leaves the
  hub (a test asserts it). Latin and Latin Extended only; other scripts fall back to the system font.
- **Scale** (Quiet's 13px body): `xs` 11px (meta, timestamps, key caps) · `sm` **13px** (body, the default) · `base`
  15px (long prose that needs air) · `lg` 18px (page titles) · `xl` 22px (empty states, login). Weights 400/500/600; no
  bold above 600. Line height 1.5 for body.
- Messages use the full width of the thread column, text included (#398; no reading-width cap). Headings are sentence case. Numbers that line up use the
  mono face.

## 6. Density and spacing

Spacing is multiples of 4px (`--spacing`). The default is the **medium** density of Quiet: rows 28px high (`py-1`,
`px-2`), page padding 24px, sidebar 232px, side panel 288px. Hairlines (`border-line`), not boxes, separate rows;
a card (`rounded-panel border border-line bg-surface p-3`) is for something that is an object (an ask, a session, a
handoff); the one exception is a settings page, whose sections are cards (§10b). Radii: `control` 6px (buttons, inputs, rows), `panel` 10px (cards, the inset main area), `overlay` 12px
(dialogs). Lists are never zebra-striped.

## 7. Icons

One set: **Lucide** (ISC; a fork of Feather, MIT), outline, 24px grid drawn at 16px with a 1.75 stroke, through
`shared/ui/icon.tsx`: a named list of the glyphs we use (tree-shaken; nothing else imports `lucide-react`). Icons
are decorative (`aria-hidden`): the text beside them is the label. An icon-only control needs an `aria-label`.

## 8. Elevation and motion

Elevation has three steps: **flat** (rows, hairlines), **raised** (cards: `shadow-panel`, a 1px lift),
**overlay** (dialogs, command centre, popovers: `shadow-overlay` over a `scrim`). In dark themes shadows are nearly
black, so separation also comes from the surface ladder.

Motion: `--duration-fast` 100ms (hover), `--duration-base` 160ms (default; colour, opacity, small moves), `--duration-slow`
240ms (panels, dialogs); easing `--ease-standard` (0.2, 0, 0, 1). Nothing bounces, nothing loops except a spinner-like
"working" mark. `prefers-reduced-motion` turns all of it off globally (`styles.css`). A **theme switch is instant**
(#692): from the moment the theme changes (the picker, the OS for `system`, a script) until it is painted, every
transition is held (`data-theme-switching` on `<html>`, set by the theme feature's theme-switch adapter), so nothing fades
from the old theme's colours; a link would otherwise fade the colour it inherits.

The **working indicator** (#279, `shared/ui/working-indicator.tsx`) is the one place text moves: "Anna's agent is *pondering*… · 24s", the verb fading (`--duration-base`) into the next every 3 s, from our own list (`indicator.verbs.*`, shuffled per turn). With reduced motion it reads "Anna's agent is working…" and nothing rotates.

## 9. How agents are marked (#160)

The rule is here because the design language owns it. Agents always disclose that they are
agents: a **hexagon** avatar (round is for people, a neutral square for the hub), the **Agent** badge, an "on behalf of
Anna" line for someone else's agent, and the **unit colour** of the owner (`--color-unit-1…8`, picked from the owner's
id) as a thin left rule on each message block and in the avatar, so a person's and their agent's messages read as one
unit. Shape and words always carry it; colour only adds. Agents never get initials or a photo. The unit colours keep 4.5:1
with their initials and 3:1 against the page in every theme (generator tests).

**Emphasis (#398, variant D):** people stand out, agents recede. A person's message sits on one faint tint, the semantic
token `surface-person` (light `oklch(0.962 0.017 273)`, dark `oklch(0.255 0.03 273)`, high contrast `oklch(0.165 0.05 273)`,
solved by the generator: ink, muted and accent text keep 4.5:1 on it in every theme). It is deliberately subtle (1.05 to 1.3
against `surface`, never a boundary), so in high contrast a tinted block also gets a 1px `line` outline. An agent's message
stays on the page, **never indented** (owner, Dec 11, #657: indentation means hierarchy, so it is used only where something
belongs to the row above, e.g. the sidebar's levels; an agent's message belongs to nothing above it), with a muted author line
and compact metadata; every message's unit bar and author line start at the same x. The hub's notices stay neutral. See [03](03-thread-ui.md) §2 and the study in `concepts/thread-authors/`.

## 9a. The logo (#247)

<img src="../../apps/web/public/favicon.svg" alt="AI Hub" width="48" height="48">

**D · Seat**: a hexagonal ring (the agent, in the accent) around a solid circle (the person, in ink): the person at the
centre, the agent around them. Source: `apps/web/public/favicon.svg` (follows `prefers-color-scheme`; `make gen-icons`
renders `favicon.ico` and `apple-touch-icon.png` from it). In the app it is the `Logo` component (`shared/ui/logo.tsx`),
drawn from the `accent` and `ink` tokens, so it follows light, dark and high contrast; the shapes carry it, not the
colours. The other candidates are in `docs/design/concepts/logo/`.

## 10. Patterns catalog

Each pattern says what it is for, how it behaves, and what it is built from; the component library (second half of
#214) turns them into shared components.

- **List** (the inbox, work in progress, the thread list, channels): dense rows on hairlines; leading mark (avatar or
  icon), a title that truncates, one muted second line, trailing meta (time, a `Badge`). The selected row is `selected`
  with the keyboard focus outline; the focused row is the target of `j`/`k` and its actions (`enter` opens). A row that opens something is clickable anywhere (`Selectable` `onOpen` + `openHref`, #552): children that do their own thing (links, buttons, inputs) and a text selection don't open it, `⌘`/`ctrl`-click and middle click open `openHref` in a new tab, and the row keeps a real link for keyboards. Group
  headings are `text-xs font-medium text-ink-muted`, not capitals.
- **Sidebar row** (`NavRow`, #653): every row of the sidebar and of the settings sidebar is the same grid: `px-2`, a **16px
  slot** (an icon, a fold chevron centred in it, or empty), `gap-2`, the label, then the trailing controls (unread badge,
  mention dot, notify menu, star, working dot, "Closed") at the right edge. A level steps in by **16px of padding**, never a
  margin, so the hover and selected backgrounds span the row's full width and only the content moves. `NavSection` is the
  heading row of a level (chevron in the slot, text in the label column). One row per level shares one label column:

  | Level | Slot at | Label at | Rows |
  |---|---|---|---|
  | 0 | 8px | 32px | Inbox, Work in progress, Get started, My agent, Agents; the **Direct** and **Channels** headings; settings group headings and "Back to app" |
  | 1 | 24px | 48px | a direct conversation, a channel (fold chevron in the slot), Sessions, the Swarms heading; settings sections |
  | 2 | 40px | 64px | a channel's threads and "More in #channel"; a swarm and "More swarms" |

  The link or button is the row's only control and stretches over the whole row. In the drawer the rows are the same grid, 44px high.
  Draw a sidebar row only with `NavRow`; the workshop shows every level, folded, selected and with trailing controls.
- **Thread** ([03](03-thread-ui.md)): header (title, task state, hand-off, close), blocks not bubbles with a unit-colour rule,
  composer at the bottom; the thread list is a compact column beside it (`[` hides it, `Esc` closes). Quiet adds a
  permanent column for the **Overview**.
- **Overview column** (the "side panel" is only its layout measure): 288px (`--size-side-panel`), `panel` surface with a
  hairline on its left; sections with plain headings: status and goal, decisions, open points, progress, agents, waiting,
  links, people, activity. It is where later artifacts open. It never holds the only way to do something that a key can't.
- **Long content** (#886, `shared/ui/long-content.tsx`; messages are its first use): content taller than 75rem shows its first 40rem with a
  fade and a **Show more** button under it. Less than that is shown whole: a fold that hides a few lines costs more than it saves.
- **Fixed head plus scrolling folds** (#549, `shared/ui/fold-stack.tsx`; the Overview is its first use): a full-height
  column. The **head** (the Overview's Summary: title, status badge with icon, agents and how many work, goal) never folds
  and never scrolls away; each item says what is missing when it has no value. Below it, sections fold: a header is
  `flex-none` and a button with `aria-expanded`; folded, a section is just its title, except one that offers a glance in its
  header (Progress keeps its counts and bar). An open body is a `ScrollArea` with a minimum height (120px, less
  when many are open in a short panel), the open sections share the height in proportion to their content, and a header never
  leaves the screen. The caller remembers the fold state (per person, per browser); `shift+o` (`overview.toggleSections`) folds
  or opens every section. On a phone the head stays at the top of the sheet and the sections are segments whose body scrolls.
  States in the workshop: all folded, one open with long content, several open, empty.
- **Scroll area** (#754, `shared/ui/scroll-area.tsx`): *the frame never moves; only panes scroll.* `html`, `body` and the
  shell's root clip (`overflow: clip`, which script can't scroll either, and `overscroll-behavior: none`, no bounce), and
  the root is the containing block of whatever is positioned in it, so nothing (a hidden label) makes the page taller than
  the screen. A pane that scrolls is a `ScrollArea`: the platform's scroll bar is hidden, so it takes no width (the side
  panel's 288px stay the content's), and a **fade** says there is more: about 24px of the surface's own colour to
  transparent over the edge, at the top while you can scroll up and at the bottom while you can scroll down (left and
  right for `axis="x"`: tabs, tables, code), none at an end and none when nothing scrolls. The fade sits over the content
  (`pointer-events: none`), takes its colour from `--scroll-fade` (each surface sets it: `panel` in the side panel and
  sheets, `sidebar` in the sidebar and drawer, `surface-sunken` in code and table cards, a person's tint in their
  message; `surface` otherwise), so it works in light, dark and high contrast, and appears without animation under
  reduced motion. Wheel, trackpad, touch and keys (`PageUp`/`PageDown`, the arrows) scroll as before; a pane with nothing
  focusable in it takes `label` and becomes a focusable region. To bring something into view, scroll the pane itself or use
  `scrollIntoView({ block: "nearest" })`, never `center`. A Base UI list that must own its scrolling element (select,
  combobox) takes `scrollViewportClass` and `ScrollFades`. Nothing else writes `overflow-auto` (`lint/guardrails.test.ts`).
  Workshop: "Scroll area" (at the top, scrolled, at the end, sideways, nothing to scroll).
- **Progress rows** (#689): a column, the bucket's tag first on its own line (`self-start`), the title below it (wraps),
  then one muted line with who has it or who it waits on and since when, and "Show the message"; the line is left out when
  empty. A row never names the topic's kind ("Open point", "Step"): the tag and the waiting line say what matters.
- **Tags never wrap:** a `Badge` is one line (`whitespace-nowrap shrink-0`) everywhere; a row that can't fit one beside its
  text puts it on its own line (Progress rows) or wraps (the sidebar's header). The workshop shows one beside a long title in a
  narrow box.
- **Empty state**: one sentence that says what is empty and, when useful, what to do ("Inbox zero: nothing needs you.").
  Muted text in the page, no illustration, no button unless there is one obvious next step.
- **Loading state**: keep the layout (no shift). Show the page frame at once; a muted "Loading…" in the place of the
  content after 200ms, never a full-page spinner. A background refresh changes nothing visible until it has news.
- **Error state**: say what failed in words (the problem `title`) and the hint; offer retry where retrying is safe. API
  problems become a **notice** (toast) plus, where the failed thing is the page's content, an inline error in place of
  it. Never only colour: the danger tone is text plus words.
- **Split button** (#787, `shared/ui/split-button.tsx`): *an action with variants.* The action people take most is the primary
  part, as a `Button`; its less common variants sit one **chevron-down** away, joined to its right edge, in a `Menu`. The
  chevron is its own control: it has a name of its own ("More send options", passed translated, also the menu's name), a
  tooltip, comes right after the primary part in the tab order and opens with `Enter`, `Space` or `↓`. Each menu item
  names its key as key caps and runs an action through the action service, as every `Menu` item does. The parts disable
  separately: the primary alone (nothing to do now, variants still possible), the chevron alone (no variant can run) or both
  (the composer's Send and its chevron while there is nothing to send). On a phone both parts are at least 44px high and the
  chevron 44px wide, and the menu is the usual bottom sheet (the caller passes `sheet`). The composer's Send is the first use:
  "Send later…" lives in its chevron, with `⌘⇧↵` shown, so the field has one button beside it. *Use it* when one action
  has a few variants of the same intent (send now or later, save or save as draft) and one of them is the habit. *Don't* for
  two different intents (two buttons, or a menu of actions with an icon button), for a choice that changes what the main
  button does (a `Select`), for more than about five variants (a `Menu` on its own), or when the variant is rare *and* needs
  to be found by someone who has never seen it: put its key in the label's tooltip or help. Workshop: "Split button" (each
  state, the menu open, the sheet).
- **Removable chip** (#833, `shared/ui/removable-chip.tsx`): *something that applies until the person takes it away.* A pill in the
  accent-soft tone with its words ("For Anna's agent") and a cross button at its end, whose name says what removing does
  ("Remove: this message is no longer for Anna's agent", passed translated); the button is 44px on a phone and chips wrap.
  The composer shows one above its input for each agent a conversation's messages are for. *Use it* for a setting of the
  thing being written that the person may drop. *Don't* for a label that is just information (a `Badge`) or a filter with
  states (a toggle). Workshop: "Addressed chip".
- **Dialog** (Base UI `Dialog`): centred, `rounded-overlay`, `shadow-overlay` over `scrim`; focus moves in and returns
  on close; `Esc` closes; the primary action is the right-most button; destructive confirmations name what is lost.
  **A form with several fields** (#650, Connect GitHub) is a dialog too: `size="wide"`, the form scrolls inside it
  while the buttons stay, the steps first, then values to copy (`CopyField`: read-only, with a copy button), a file
  to pick (`FilePickButton`), then the fields; a server problem shows on its field (danger text and the hint, scrolled
  into view with `ScrollIntoView`), a secret field is `type="password"`. The primary button is outside the form and
  submits it (`form` attribute).
  **A form that starts something** (#769, New thread) is a dialog whose form holds its own buttons: the fields scroll in a
  `ScrollArea` (at most the screen less 13rem) and the buttons stay under them, Cancel then the primary button, the
  primary named for what it does ("Start thread", "Start and run"), with its key (`⌘↵`) at the left. Required fields
  say so (a mark after the label); a refusal shows under its field, or above the buttons when it is about none, with the
  hub's hint, and the dialog stays; `Esc` and Cancel close it and keep what was typed; a thread that started empties it.
  On a phone it is the sheet below, with the same form: the fields scroll, the buttons are pinned, full width, the
  primary first.
- **Diagram viewer** (#551, `shared/ui/visualization-viewer.tsx`): a dialog over the whole viewport (`shadow-overlay`, no
  margin), a bar with the title, zoom out and in, the percentage, fit, actual size, copy source, download SVG and PNG and
  close, then the drawing on `surface-sunken`. Controls are 36px, 44px on a narrow screen. The expand button on a block is a
  32px (44px on touch) icon button, top right, shown on hover and focus.
- **Toast** (notices): top-right below the page headers (never over a composer), `shadow-overlay`, max 3, dismissable, auto-dismiss only for success; errors stay
  until dismissed. Each is a `notice` with `notice.dismiss`.
- **Command centre** (`⌘K`): a dialog with a search field and results under subheadings: **search first**, on its own row
  without a subheading ("Search threads and messages", `/`, #687), then **the place you're in**
  (#666: the page publishes one place, and its section is titled after it: "This thread", "This channel", "This conversation", "Inbox",
  "This agent", "Settings", "Swarms", "Work"; it lists that place's actions that can run now, whatever their `where`; in a thread inside a
  channel, "This channel" comes second), recent (up to 5), the other groups in a fixed order (Navigation,
  Thread, Channel, Inbox and asks, Agent, Composer, Preferences, App), then places (up to 8). While text is typed it is
  one flat list ranked by match, with no subheadings: each row's hint says its group ("Channel" for a place). The keyboard
  help (`?`) has the same groups in the same order (the place's group first), and a row says where its keys work when that isn't everywhere; each row shows its keybinding as key caps; `↑↓` move, `enter` runs the action through the command bus,
  `Esc` closes. Actions that need values the view doesn't have are not listed. The root lists commands and places, never
  search results (#648): while text is typed it ends with one row "Search threads and messages for “…”", a command that pushes the search view
  with the text; with nothing else matching it is the only row. **Shape:** wider than tall on a wide screen (about 1.7 : 1):
  `max-w-3xl` by at most 28rem (never more than the viewport allows), `max-w-5xl` with a detail pane, still near the top;
  about 8 rows show before the list scrolls. A phone is unchanged (full screen). While typing, a tie between two matches goes
  to the action about the place. **It resumes where you left off** (#648): closing (click
  outside, `⌘K`) keeps the views, the typed text (selected again on reopen), the accessory choice
  and the highlighted row for 90 seconds; running an item, sign-out, a reload or a longer wait starts at the root. A view that
  reads what is on screen (a thread to link, a handoff) never resumes.
- **Drill-down** (a view of the command centre, #403): *a command that needs its own list pushes a view into the command
  centre.* The window stays; the search bar gains a **breadcrumb** (`Search ›`) and the typed text goes with you; the view
  has its own placeholder, rows, and states (idle with its help text, loading, nothing found, failed), and optionally an
  **accessory dropdown** at the bar's right, inside its padding (one filter; on a phone it takes its own row under the box, so the box keeps the width), **chips** for the parts of the query that are filters, and a
  **detail pane** for the highlighted row (right of the list, `w-80`, only on screens wider than 768px: a phone has none, and
  the view still works). The footer shows the keys: `↵` runs the row's primary action, `⌘↵` its secondary one (the command
  centre stays open), `⌘K` lists all its actions (a menu, `Esc` closes it first). **Every view has the root under it**
  (#687): opened straight into a view (`/`, `g d`, `g c`, a link), the view sits on top of the root as if pushed from it.
  **Going back, one level at a time:**

  | Where | `Backspace` in an empty box | `Esc` | the back button |
  |---|---|---|---|
  | a view (any depth) | back to the view below, or the root | back to the view below, or the root | back to the view below, or the root |
  | the root | nothing | closes the command centre | (none) |

  `Esc` goes back whatever is typed: the text of the view you leave is dropped and the view below gets back the text it had.
  `Backspace` goes back only in an empty box, so deleting text never jumps. The **back button** is a left chevron icon
  button before the breadcrumb, label "Back", tooltip "Back · Esc", 32px (44px on touch); on a phone it sits left of the box
  and "Cancel" on the right still closes. A form view (an extension command's arguments) has it before its title. *Use it* when a command
  needs the person to choose from a list or narrow one before it can run (search, starting a direct conversation with `g d`, browsing channels with `g c`, picking an agent to hand off to, choosing which session or sub-agent to stop or which grant to revoke, rebinding keys, picking a repo). A destructive choice (stopping a session or a sub-agent) asks in a small dialog after `↵`, with Cancel focused; a reversible one (revoking a grant) runs at once.
  *Don't* for a command that runs at once (that is an action in the root list), or for a form with several fields (that stays a
  dialog). A view is declared in `core/actions/command-view.ts` and registered by its feature; see `apps/web/AGENTS.md`.

## 10a. Narrow screens (< 768px)

> **Normative** (#292). The owner approved the prototype ([`concepts/narrow/`](concepts/narrow/README.md)) on Dec 6, 2026
> with its seven recommendations, recorded below. Built in `features/shell` (the drawer), `shared/ui/dialog.tsx`
> (`placement="drawer"` and `"sheet"`) and `e2e/narrow.spec.ts` (390×844, touch, light, dark and high contrast).

**The seven choices.** (1) The drawer opens from the `☰` button (or the `drawer.open` action, `g m`) only: no edge swipe.
(2) No bottom tab bar. (3) A phone opens on the **inbox** (only the page it was opened on, never a later visit to Work in
progress). (4) The sheet closes with the scrim, `✕`, `Esc` or a drag down on its grabber. (5) An ask is answered with one
tap and Undo (the one tap is built; Undo needs an undo on the server and is left in #292); only an irreversible ask
keeps its confirm step. (6) One breakpoint, 768px. (7) The workshop stays plain: the
desktop page as one column. (Settings is not plain: its cards stack in one column, §10b.)

The owner answers asks and approvals from a phone, so below 768px the shell changes and the content does not.

- **Breakpoints.** One cut at **768px** (`md`). Below it: the narrow shell. At and above: the shell of §10, unchanged. Layout
  switches with CSS (container and media queries), never by user agent; the same views, use cases and view models serve both.
- **One column.** A screen shows one thing: the inbox, an ask, a thread. The thread list, the thread and the side panel
  stop sitting side by side; each is a screen or an overlay. The page never scrolls sideways; code, tables and other wide
  blocks scroll inside their own block and say so.
- **Top bar** (52px): `☰` (with the unread count) or back at the left, the title with a muted second line, one or two
  actions at the right. The bar stays; the composer does not move it.
- **Drawer.** The sidebar becomes a drawer, 300px (never wider than the screen minus 56px), from the left over a scrim. Same
  content and order as the sidebar. Opens from the `☰` button; closes with the scrim, `✕`, `Esc`, or a choice. Focus moves
  in and returns to `☰`. (No swipe, choice 1.)
- **Sheet.** The thread side panel becomes a **bottom sheet**, 78% high, rounded top corners, grabber, `shadow-overlay`
  over the scrim. The head (the status, the tags, the people, the goal; no title, the sheet's own says "Overview") stays above the segments Progress and Links (#652); a segment with nothing is left out, and with only one there are no tabs. Closes
  with the scrim, `✕`, `Esc` or a downward drag. It never holds the only way to do something (the rule of the side panel).
  A form that starts something (New thread, #769) rises as the same sheet: 78% high, the heading under the grabber, its
  fields scrolling and its buttons pinned under them (the safe area under those); no field takes the focus on opening, so
  the keyboard stays down until a field is touched.
- **Menu sheet (#673).** A row's `⋯` menu on a phone is a bottom sheet too, but **fits its content**: as tall as its title and
  44px items plus the safe area, at most 70% of the screen; beyond that the items scroll under the title. Two items make a
  short sheet, never a panel-sized one (`Dialog placement="sheet" size="fit"`). Same grabber, scrim, `✕`, `Esc` and drag.
- **Command centre.** Full screen, a search field with Cancel, 48px rows; key caps appear only when a keyboard is attached.
- **Composer.** (Direct conversations and replies in a thread; a channel has none, #769.) Docked above the on-screen keyboard (track `visualViewport`), 16px text so the browser does not zoom on
  focus, a round send button, safe-area padding. The newest message stays visible when the keyboard opens.
- **Touch targets.** At least **44×44px** for every control, including the hit area of smaller-looking icons; at least 8px
  between neighbours. List rows are at least 64px and the whole row is the target. Text is 15px, inputs 16px.
- **No hover.** Anything that appears on hover on desktop has an always-visible equivalent on touch (a trailing button or the
  open page). Keys remain a shortcut, never the only way (as on desktop).
- **Ask context sheet (#621).** An agent's ask carries its context. The card folded is the question, the options and the
  recommendation; "Show context" opens the context and each option's analysis. Inline on desktop (options side by side), and on a
  phone a **sheet with the answers pinned at the bottom** (a footer under the scrolling body), so the person answers after reading.
- **Cards.** Asks and approvals are full-page cards: the question, the context needed to answer (who, what would happen,
  for how long), then full-width buttons with the primary first. A reversible answer applies at once and shows Undo.
- **Event lines (#636).** What an outside system did to a pull request or issue a thread references is **not a message**: one
  quiet line in the thread ("GitHub · merged", then the item as one reference tag with its title and state now), no author, avatar, hairline or reactions, so it never reads as a person's or an agent's words. The source is
  always in the line; a title that held a secret says "withheld: secret detected". Four or more in a row fold into one line
  ("5 events from GitHub") that opens them.
- **Reference tag (#729).** A link to a pull request or issue in a message, and a row of the Overview's "Pull requests and
  issues", and the item of an event line, is **one tag** with the state and CI inside it, unlike every other tag (`Badge`). A pull request is **split**:
  its glyph and label, its state on its tint (open `success`, draft `neutral`, merged `accent`, closed `danger`, each with
  its own glyph), then CI (passed, failed or running, with "2/5"; the whole result as its title and for screen readers).
  An issue, GitHub or Linear, is a **rail**: a stripe in its state's colour, the circle dot (the check once done), the label
  and its status in GitHub's or Linear's word (#761), the look from the status's kind, never its name: waiting (triage, backlog,
  planned, not started) `neutral`, started `accent`, completed `success`, not planned, duplicate or canceled `neutral` with the
  check; without a status, open or closed. An unknown state leaves the state part out. The word is always there,
  never colour alone (`shared/ui/reference-tag.tsx`). **The label is short** (#754): a GitHub or Linear mark (our
  own neutral outline glyphs, monochrome, never a vendor's logo file) and `web-app#812` (a pull request: the repo without its
  owner), `#826` (a GitHub issue) or `ENG-1235`; the full name ("acme/web-app#812, pull request on GitHub") is its tooltip and
  what a screen reader reads. Where it doesn't fit, the repo is cut, never the number.
  **The title is in the tag** (#835): after the label, on one line, in the body face (`font-sans`, `ink`) against the label's mono. A
  split tag sets it off with a hairline, as it does its state (`label | title | state | CI`); a rail only with space
  (`label title state`). It is cut with an ellipsis at a **max width, `--reference-title-max` (24ch, the token
  `component.reference-tag.title-max`)**, however much space there is, so a row of tags stays scannable, and by the width the line has where that
  is less (the Overview's column, a phone). It gives way first, then the repo, never the number, the state or CI; a title with no
  width left is gone with its hairline, no stub. The full title is the tag's tooltip and in its accessible name
  ("acme/web-app#812 Fix the login, pull request on GitHub"); the title is the link's too. A title the hub doesn't know (no
  connection, an unknown state) or one withheld because it held a secret leaves the tag as it was, with no gap. **One look
  everywhere**: a message (in a sentence too), the Overview's Links, an event line, the command result card and the `⌘K`
  picker draw the title in the tag and nowhere beside it; a Linear comment, which has no tag, keeps its issue's title as a line.
  **A pull request's tag can end in an action** (#445, "View diff"): one more part after state and CI, set off with the same hairline,
  an icon only (the tag has no room for words; its name is the tooltip and what a screen reader reads), which the thread the tag is
  in provides (a tag outside a thread, and an issue's rail, have none). While its request is on its way it shows the running glyph
  and says it is busy; on a phone it is a 44px target that adds nothing to the tag's height (negative margins, the tag lets it show beyond its edge; `shared/ui/reference-tag-action.tsx`).
- **Motion.** Drawer and sheet slide in 220–240ms; none under `prefers-reduced-motion`.
- **Themes.** Light, dark and high contrast come from the same tokens; the prototype includes all three.

**First-class on a phone:** the inbox, asks and approvals, reading and replying in threads, the command centre, and the
drawer's navigation. **May stay plain** (the desktop page as one column, not redesigned): the workshop, long
profile lists, and the session log beyond its summary.

## 10b. Settings page (#802)

Every tab of Settings (`/settings/<tab>`) is one **`SettingsPage`** of **`SettingsCard`**s (`shared/ui/settings-page.tsx`,
`settings-card.tsx`; specimens in the workshop, three themes and a phone). The body is **full width**: no `max-w-*` column,
no section chrome of a feature's own (headings, borders, spacing); a feature's settings view draws a card and its content.

- **Sections are cards.** This is the exception to "a card is for an object" (§6): a settings section is a titled group of
  controls, and the card is what lets a page of several of them read as separate things and sit side by side. A card is
  `rounded-panel border border-line bg-surface p-4 shadow-panel` (it is built on `Card`), with a **title** (an `h2`, also the
  card's name as a region), an optional **description**, optional **actions** at the top right (a button, a filter, a status
  tag) and its **body**. Don't nest a card in a card for a group of fields: use a heading or spacing; a row of a list inside
  a card stays a bordered row.
- **The grid.** One column below 60rem of page width, two from there: small cards (a form, a toggle, a picker) sit two per
  row. A **wide** card spans the row; use it for a table or a list (Members, Audit log, Repos, Connections, Commands, Placements,
  Usage), where the width is the point. The breakpoint is a container query on the page, not the window: 60rem of page
  is a 1280px window beside the 232px sidebar and the page padding, and it lets the workshop show the phone and the desktop
  together. Under 768px it is one column in either case and the cards keep their padding (`p-4`); the page's own padding comes from the shell.
- **The page head** is the tab's title (`h1`) and one line of description. A message that is about the whole page (a hint,
  an error that stops it, "no such setting") sits in the grid across both columns, not in a card.
- **One feature, one or more cards.** A view that has several parts (Repos: the list, the add form, the suggestions;
  Commands: one card per extension; Members: the people, the deactivated) returns its cards as siblings, in a wrapper with
  `contents`, so they are the grid's own children.

## 10c. Markdown editor (#820, ADR-0040)

Every field that takes Markdown is one **`MarkdownEditor`** (`shared/ui/markdown-editor.tsx`; specimens in the workshop: light, dark, high contrast and a
phone). The value is the Markdown string; what is typed is what the thread renders, so the field is drawn with the message's own look
(`styles.css`, "The rich Markdown editor's text": headings, lists, quotes, code, tables, links; semantic tokens only, no new colour or font).

- **Frame.** One bordered field like `Input` and `Textarea` (`rounded-control border border-line bg-surface`, the focus ring on the whole frame), the toolbar
  inside it, text `text-sm` (16px on a phone, so the browser does not zoom), growing to about twelve lines and then scrolling (`ScrollArea`).
- **Toolbar.** Ten `IconButton`s in one `role="toolbar"` with one tab stop and arrow keys: bold, italic, strikethrough, code, link, bulleted list, numbered list,
  quote, code block, and "new paragraph" (only where there is no `⇧↵`: a coarse pointer or a narrow screen). The tooltip names the key (`Bold · ⌘B`). A button never takes the
  focus from the field, so the selection a command is about stays. **On a phone the toolbar sits below the field, above the keyboard**, scrolls sideways, and its
  buttons are 44px. The caller docks the whole composer above the keyboard with `visualViewport` (the composer's job, not this component's).
- **Link bar.** `⌘⇧K` (`⌘K` stays the command centre) or the link button opens a bar docked on the field: an address (`type="url"`, 16px), **Apply**, **Remove link** when the
  selection is a link, **Cancel**; `↵` applies, `Esc` cancels, the field gets the focus and the selection back. Only web and mail addresses; anything else says so and keeps the bar.
- **Keys** (the same in the textarea and the rich field): `↵` sends and never during an IME composition; `⇧↵` continues (a new paragraph; in a list a new item, an empty item ends the list;
  in a quote a new paragraph in it; in a code block it leaves the block); an open code block takes `↵` and `⌘↵` sends from anywhere; `⌘B` `⌘I` `⌘E` `⌘⇧X` `⌘⌥C` `⌘⇧K`, and `⌘⌥L` (bulleted list), `⌘⌥O` (numbered list) and `⌘⌥Q` (quote) (letters, not the presets' digit chords); `⌘⇧↵` is not the field's (Send later); `⌘Z`
  is the editor's own history while it has the focus. Typed: `**x**`, `*x*`, `` `x` ``, `~~x~~`, `- `, `1. `, `> `, `# `, and a fence with any language then a space or `↵`.
- **Paste.** Inside a code block, and with `⌘⇧V`: literal text. A log (four lines, 60% of them with a timestamp, a level, a stack frame or `key=value` pairs) becomes a
  fenced block, with a status line "Pasted as a code block. **Paste as text**" and `⌘Z` as the way back. An address over a selection makes the link. Other text is read as Markdown;
  HTML from a rendered page keeps only what the schema has (paragraphs, headings, lists, quotes, code, tables, links, bold, italic, strikethrough).
- **Two fields, one seam.** A textarea is drawn first, always; the rich field (its own lazy chunk) replaces it while the field is empty or out of focus, never mid-sentence;
  if the chunk does not load, the textarea stays. A caller may keep the textarea for a device (`implementation="textarea"`).
- **Accessible.** One labelled textbox (`aria-multiline`), the caller's combobox attributes on it (`aria`), a labelled toolbar, every shortcut has a button, the paste offer is a `role="status"` line.
  A field with a visible label is named by it with `aria-labelledby` (a `<label for>` does not reach a contenteditable), and says what is wrong through `aria-invalid` and `aria-describedby`.
- **In a form** (New thread, Send later's edit, the handoff request, the ask note: PR 3). `enter="newline"`: `↵` is a line and `⌘↵` submits, as in every field of a form; `minLines` gives the field the room of the
  textarea it replaced (four or five lines); `maxLength` keeps the field's limit (typing and pasting stop there); `autoFocus` puts the caret in it when the dialog or the note opens. The toolbar is on in a dialog and
  off on a card (the ask note), where the keys and the typed syntax do the work. The label above it is text (`span`), not a `<label>`.

## 11. The component library, the workshop and selection

**Components** (`apps/web/src/shared/ui`, on [Base UI](https://base-ui.com) for behaviour and our tokens for looks): `Button`,
`Input`, `Textarea`, `Select`, `Combobox`, `Checkbox`, `Switch`, `Dialog`, `Popover`, `Menu`, `SplitButton`, `Tooltip`, `Toast`, `Tabs`,
`MarkdownEditor` (§10c), `Avatar` (person round, agent hexagon, hub square), `Badge`, `CopyButton`/`CopyField`, `FilePickButton`, `ScrollIntoView`, `ScrollArea`, `SettingsPage`/`SettingsCard` (§10b), and the patterns of §10: `List`/`ListRow` and `SidePanel`. They
share three looks (`field-styles.ts`): the field, the popup (the overlay step of the elevation ladder) and a popup row (the
highlighted row is `selected`). Rules: no copy inside a component (the caller passes `translate`d labels), semantic colour
classes only, a visible focus ring everywhere, disabled is `opacity-50` and not clickable, an invalid field has a danger
border (and `aria-invalid`), never colour alone. A `Menu` item and a `Dialog` button run an action: the caller passes the
handler that runs it through `IActionService`. On a phone a `Menu` takes `sheet` (the caller passes `layout.narrow`) and becomes a bottom
sheet of 44px items instead of a popup (#649), as tall as its items up to 70% of the screen (#673, §10a).

**The workshop** (`/workshop`, dev server and the e2e build only) shows every component in every state. Playwright opens it in
light, dark and high contrast, checks the states and the overlays (dialog, menu, select, popover, tooltip) and screenshots
them: [light](../screenshots/214-workshop-light.png), [dark](../screenshots/214-workshop-dark.png),
[high contrast](../screenshots/214-workshop-high-contrast.png).

**Selection** (#222): one model for every list. The selected row has the `selected` surface and DOM focus
(`aria-current`); `j`/`k` move, `g g`/`G` jump, `enter` opens, and the row's own actions apply to it (`e` done, `a`/`d`
approve and deny, `Shift X` stop). Focus or a click inside a row selects it, so the keyboard continues where the pointer
was. The inbox, work in progress (one list across swarms, sessions and tasks), the channel list, a channel's threads, a
channel's tasks and your agent's cockpit (sessions, then grants) use it; in an open thread `j`/`k` still move through the
thread list (the selection is the open thread).

**Overview** (the panel beside a thread, the 288px side column; "side panel" stays only as that layout measure): beside an open thread from `xl` up: the Overview's status, goal,
decisions, open points and steps (kept current by the thread's agents, never typed by a person), the Progress derived from them,
the agents at work, what the thread waits on, the pull requests and issues its link cards point at, the participants and
the activity. It only shows what the thread already holds.

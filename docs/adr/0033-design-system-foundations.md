# ADR-0033: Design system foundations: Linear-like, Base UI, generated themes, keyboard first

- **Status:** Accepted (amends ADR-0018's choice of Radix)
- **Date:** 2026-12-04

## Context
The web app is the primary surface (ADR-0024 amended) and the thread is becoming a workspace, yet the design system is a
handful of components and 69 colour tokens, and of Radix (ADR-0018) only `@radix-ui/react-slot` is used. Features land
with their own patterns. The owner decided the direction (Dec 2026) after research into Linear's redesign, design tokens
(W3C DTCG 2025.10) and headless component libraries.

## Decision
1. **Direction: Linear-like.** Calm, neutral and dense; hierarchy through greys and elevation, not colour; text and code
   first; agents always recognisable (#160); light, dark and high contrast.
2. **Headless components: Base UI** (MIT; by the team that built Radix; shadcn/ui's default since 2026), replacing Radix
   from ADR-0018. Styling stays Tailwind with our own tokens; no company design system (ADR-0003).
3. **Tokens in three layers** (DTCG): primitives, semantic tokens (what components use, what changes per theme),
   component tokens only where needed. **Themes are generated** in OKLCH from three inputs (base colour, accent,
   contrast), as Linear does, so light, dark and high-contrast themes come from one generator.
4. **Keyboard first, with a command centre.** Every **action** (glossary) is registered once (id, label, where it
   applies, default keybinding) and can be run from the **command centre**, a Raycast-like search box, and by its
   **keybinding**. Buttons and menus run the same actions. People can change their keybindings (later; the registry is
   built for it from the start).
   **Every action runs through the command bus** (ADR-0018): an action holds no logic of its own; it names the one
   **command** it creates from its context (the selected thread, the open space…), and that command goes through the bus
   and its middleware to its handler, exactly as a button's click would. So a keybinding, a menu item, the command centre
   and a button can never behave differently, and an architecture test fails if an action does anything but create a
   command.
5. **Concepts before building.** New directions start as HTML prototypes of the main screens, in a few variants; the
   owner picks one; behaviour is defined per component before it is built (Linear's process).
6. **A component workshop** (a page in the app in dev mode) and Playwright screenshot tests keep components consistent.

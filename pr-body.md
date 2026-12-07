Closes #447

`g d` and the root row "Start a direct conversation" open the command centre in a new `chat.direct` view, replacing the direct-message picker dialog (first of the #404 drill-down slices).

- **View** (`chat`'s `chat.feature.ts`): people and agents you can talk to, fuzzy-filtered by the command centre; hint is the handle plus "Agent of …"; accessory All / People / Agents; detail pane (wide screens only) with the latest messages of the conversation you have, or "No conversation yet".
- **Actions:** `↵` = `conversation.start` with the handle, now with `open` so the handler navigates to the conversation (`create_direct_conversation` takes an optional `open`; `registerChatFeature` gets `navigate`, like settings). Your own agent opens "My agent". `⌘K` adds "Open profile" (agent profile) when the agent's id is known. New action `conversation.new` (`g d`, `open_command_view`) replaces `picker.direct`.
- **Removed:** direct-picker view, use case, `people-picker` mapper, `"direct"` as a `PickerId`, `picker.direct`. `picker.close` stays: the channels picker still uses it.
- Docs: `actions.md` regenerated, IA doc and `apps/web/AGENTS.md` updated.
- Tests: Vitest for the mapper (items, hint, accessory, existing conversation), action and handler; Playwright `direct-view.spec.ts` (g d, root row, filter, accessory, detail, ↵, Esc, 390px, light/dark/high-contrast); the old picker's e2e tests rewritten.

Roadmap: no change (part of #404)

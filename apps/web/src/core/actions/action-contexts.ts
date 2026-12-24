// Which contexts can never be on screen together. Two actions in different contexts can fire on the same key press unless
// their contexts exclude each other, so the registry (action-registry.ts) refuses them the same keys; declare an
// exclusion here only when the views that publish the two contexts really are never mounted at once.
// `lint/action-contexts.test.ts` registers every action and fails when two contexts that may overlap bind the same key.

/** Pairs of contexts that exclude each other. */
export const excludedContexts: readonly (readonly [string, string])[] = [
	// A list publishes no rows while a thread is open (`use-open-thread.use-case.ts`: the thread actions move through the threads).
	["list", "thread"],
	// A sidebar row with focus takes `j`/`k`/`↵` first (the shell registers those actions before the list's), and
	// ends its selection when focus leaves (#553).
	["sidebar-row", "list"],
	// A row with a side panel (the agents directory) has no asks: `space` previews it, and expands an ask's context (#621).
	["list-preview", "ask"],
	["sidebar-row", "thread"],
	// The selected thread of a list is not the open thread.
	["thread-row", "thread"],
	// A settings page and the agents directory's panel replace the thread view; a thread has no panel of agents.
	["settings", "thread"],
	["agent-panel", "thread"],
	["agent-panel", "settings"],
	// The selected row of the inbox and of the Scheduled list: both have their own `e`, and they are different pages.
	["inbox-item", "scheduled-message"],
	// The Scheduled list is a page of its own: no thread is open beside it.
	["scheduled-message", "thread"],
	// A design full size (#786) is a page of its own: no thread, no swarm tabs and no list rows beside it.
	["design-viewer", "thread"],
	["design-viewer", "swarms"],
	["design-viewer", "list"],
	// A diff (#443, the panel beside a thread or its page) takes the keys of what shares the screen: the thread's `j`/`k`/`x`
	// and an ask's `n` would otherwise move the thread. `features.ts` registers the diff before them, so while the diff is
	// on screen its keys win; close it (`Esc`) and the thread's work again.
	["diff", "thread"],
	["diff", "ask"],
	["diff", "list"],
	["diff", "sidebar-row"],
	["diff", "thread-row"],
	["diff", "inbox-item"],
	["diff", "scheduled-message"],
	["diff", "design-viewer"],
	["diff", "settings"],
	["diff", "agent-panel"],
	// `c` comments on a picked line of a diff (#444); a channel's page starts a thread with it and a session row copies its command.
	["diff", "channel"],
	["diff", "own-session"],
	// The selected row of a list is one kind of item: a granted access, a sub-agent or a session.
	// A channel's page has no list of your agent's sessions (`C` starts a thread there, `c` copies a session's command).
	["channel", "own-session"],
	["grant", "sub-agent"],
	["grant", "work-session"],
	["sub-agent", "work-session"],
];

/** Whether the two contexts can never be active at the same time. */
export function excludes(a: string, b: string): boolean {
	return excludedContexts.some(([x, y]) => (x === a && y === b) || (x === b && y === a));
}

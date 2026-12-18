// The app's paths as strings (the router's routes, see app/router.tsx). Pure: views and mappers build the `href` of
// a `CommandLink` with these, so no view imports the router.

const enc = encodeURIComponent;

export const paths = {
	work: "/",
	me: "/me",
	inbox: "/inbox",
	scheduled: "/scheduled",
	sessions: "/sessions",
	agentSettings: "/settings/agent",
	settings: (section: string) => `/settings/${enc(section)}`,
	getStarted: "/get-started",
	swarms: "/swarms",
	agents: "/agents",
	/** The agents directory narrowed by expertise and repo (`?expertise=&repo=`); empty values stay out. */
	agentsFor: (filter: { expertise?: string; repo?: string }) => {
		const params = new URLSearchParams();
		if (filter.expertise) {
			params.set("expertise", filter.expertise);
		}
		if (filter.repo) {
			params.set("repo", filter.repo);
		}
		const text = params.toString();
		return text === "" ? "/agents" : `/agents?${text}`;
	},
	swarmsArchived: "/swarms?tab=archived",
	/** A thread by its id alone: the app finds its space and opens it there. */
	thread: (threadId: string) => `/threads/${enc(threadId)}`,
	meThread: (threadId: string) => `/me/threads/${enc(threadId)}`,
	channel: (channel: string) => `/channels/${enc(channel)}`,
	/** A channel's archived threads (the "Archived" filter, #287). */
	channelArchived: (channel: string) => `/channels/${enc(channel)}?archived=true`,
	channelThread: (channel: string, threadId: string) =>
		`/channels/${enc(channel)}/threads/${enc(threadId)}`,
	conversation: (conversationId: string) => `/direct/${enc(conversationId)}`,
	conversationThread: (conversationId: string, threadId: string) =>
		`/direct/${enc(conversationId)}/threads/${enc(threadId)}`,
	agentProfile: (agentId: string) => `/agents/${enc(agentId)}`,
	swarm: (swarmId: string) => `/swarms/${enc(swarmId)}`,
	/**
	 * A design (artifact) full size (#786). `variants` are the ids of the card's designs, kept in `?variants=` so the view
	 * can switch between them; without more than one it stays out.
	 */
	design: (artifactId: string, variants: readonly string[] = []) =>
		variants.length > 1
			? `/designs/${enc(artifactId)}?variants=${variants.map(enc).join(",")}`
			: `/designs/${enc(artifactId)}`,
	/** A diff full width (#443, ADR-0036): the thread's own place for reading one; `?file=`, `?hunk=` and `?mode=` follow. */
	diff: (threadId: string, diffId: string) => `/threads/${enc(threadId)}/diff/${enc(diffId)}`,
	/** A thread's path opened at one of its messages (`?message=`). */
	atMessage: (threadPath: string, messageId: string) => `${threadPath}?message=${enc(messageId)}`,
} as const;

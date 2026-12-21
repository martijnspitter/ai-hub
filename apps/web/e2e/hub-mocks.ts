// Hub API mocks for Playwright, typed from the generated spec types so they can't drift from packages/api/openapi.yaml.
// The app runs against `vite preview`; every /v1 request in a test is answered here.
import type { Page, Request, Route } from "@playwright/test";
import type {
	EventPayload,
	EventType,
	HubBootstrap,
	HubEvent,
} from "../src/core/types/hub-event.types";
import type { components } from "../src/shared/api/schema.gen";

type ServerInfo = components["schemas"]["ServerInfo"];
type Problem = components["schemas"]["Problem"];
type Actor = components["schemas"]["Actor"];
type Channel = components["schemas"]["Channel"];
type Thread = components["schemas"]["Thread"];
type Message = components["schemas"]["Message"];
type Session = components["schemas"]["Session"];
type DirectConversation = components["schemas"]["DirectConversation"];
type InboxItem = components["schemas"]["InboxItem"];
type User = components["schemas"]["User"];
type LoginProvider = components["schemas"]["LoginProvider"];
type RunnerPresence = components["schemas"]["RunnerPresence"];
type Runner = components["schemas"]["Runner"];
type ThreadSession = components["schemas"]["ThreadSession"];
type WakeGrant = components["schemas"]["WakeGrant"];
type Onboarding = components["schemas"]["Onboarding"];
type OnboardingItem = components["schemas"]["OnboardingItem"];
type OnboardingProof = components["schemas"]["OnboardingProof"];
type AgentActivity = components["schemas"]["AgentActivity"];
type ThreadOverview = components["schemas"]["ThreadOverview"];

/** The `get_server_info` example from packages/api/openapi.yaml. */
export const serverInfoExample: ServerInfo = {
	version: "0.1.0",
	api_version: "0.1.0",
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: true,
	build: "dev",
	install_command: "",
};

export type InfoResponse = ServerInfo | { problem: Problem } | "unreachable";

/** Answers `GET /v1/info` with the given responses in order; the last one repeats. */
export async function mockServerInfo(page: Page, ...responses: InfoResponse[]) {
	const queue = [...responses];
	await page.route("**/v1/info", (route) => {
		const next = (queue.length > 1 ? queue.shift() : queue[0]) ?? serverInfoExample;
		if (next === "unreachable") {
			return route.abort("connectionrefused");
		}
		if ("problem" in next) {
			return route.fulfill({
				status: next.problem.status,
				contentType: "application/problem+json",
				body: JSON.stringify(next.problem),
			});
		}
		return route.fulfill({ json: next });
	});
}

/**
 * Answers `GET /v1/events` with one SSE response carrying `events` as the hub frames them (`id:` = seq, `event:` =
 * type, `data:` = Event JSON, `: heartbeat` comments). The long `retry` keeps the browser from reconnecting during
 * the test after the mocked response ends.
 */
export async function mockEventStream(page: Page, events: readonly HubEvent[] = []) {
	await page.route("**/v1/events*", (route) =>
		route.fulfill({
			status: 200,
			headers: { "Content-Type": "text/event-stream", "Cache-Control": "no-cache" },
			body: sseBody(events, 600000),
		}),
	);
}

/**
 * A stream the test publishes to while the page is open, as the hub does when someone posts via the API. Playwright
 * can only answer a request as a whole, so each response carries what was published since the last one and asks the
 * browser to reconnect quickly (`retry`), like a long poll.
 */
export async function mockLiveEventStream(page: Page) {
	let pending: HubEvent[] = [];
	const requests: Request[] = [];
	await page.route("**/v1/events*", (route) => {
		requests.push(route.request());
		const events = pending;
		pending = [];
		return route.fulfill({
			status: 200,
			headers: { "Content-Type": "text/event-stream", "Cache-Control": "no-cache" },
			body: sseBody(events, 100),
		});
	});
	return {
		requests,
		publish(...events: HubEvent[]) {
			pending.push(...events);
		},
	};
}

function sseBody(events: readonly HubEvent[], retryMs: number) {
	return [
		`retry: ${retryMs}\n\n: heartbeat\n\n`,
		...events.map(
			(event) => `id: ${event.seq}\nevent: ${event.type}\ndata: ${JSON.stringify(event)}\n\n`,
		),
	].join("");
}

export const anna: Actor = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" };
/** Anna's personal agent: the hub embeds the person it acts for (ADR-0027). */
export const annasAgent: Actor = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
	on_behalf_of: anna,
};
export const bob: Actor = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" };

/** The `get_bootstrap` example: Anna, signed in, in no channels yet. */
export const bootstrapExample: HubBootstrap = {
	me: {
		user: {
			id: anna.id,
			handle: anna.handle,
			display_name: anna.display_name,
			email: "anna@acme.test",
			role: "admin",
			created_at: "2026-12-01T10:00:00Z",
		},
		agent: {
			id: annasAgent.id,
			kind: "personal",
			handle: annasAgent.handle,
			display_name: annasAgent.display_name,
			owner_user_id: anna.id,
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 0,
	connected_services: [],
};

const unauthenticated: Problem = {
	type: "about:blank",
	title: "Unauthorized",
	status: 401,
	code: "unauthenticated",
	hint: "Run `hub login`, or send an API token as Authorization: Bearer <token>.",
};

export type BootstrapResponse = HubBootstrap | "signedOut";

/**
 * Answers `GET /v1/bootstrap` with the given responses in order (the last one repeats); `signedOut` is the 401 a
 * browser without a session gets. Also answers `GET /v1/channels` with no channels, `GET /v1/auth/providers` with dev
 * login, every agent's presence with offline, and no work in progress, unless a test mocks them itself.
 */
export async function mockSession(page: Page, ...responses: BootstrapResponse[]) {
	const queue = responses.length > 0 ? [...responses] : [bootstrapExample];
	await page.route("**/v1/bootstrap", (route) => {
		const next = (queue.length > 1 ? queue.shift() : queue[0]) ?? bootstrapExample;
		if (next === "signedOut") {
			return route.fulfill({
				status: 401,
				contentType: "application/problem+json",
				body: JSON.stringify(unauthenticated),
			});
		}
		return route.fulfill({ json: { ...next, channels: withStars(page, next.channels) } });
	});
	await mockStars(page);
	await mockServerInfo(page, serverInfoExample);
	await mockChannels(page, []);
	await mockLoginProviders(page, [devLoginProvider]);
	await mockConversations(page, []);
	await mockInbox(page, []);
	await mockUsers(page, [bootstrapExample.me.user]);
	await mockAgentPresence(page, () => "offline");
	await mockWorkStatus(page, () => []);
	await mockOnboarding(page, () => finishedOnboarding);
	await mockOnboardingProof(page, () => freshProof);
	// Settings → My agent reads your agent's profile; a test that cares mocks its own after this.
	await mockAgentProfiles(page, (id) =>
		id === bootstrapExample.me.agent.id
			? {
					agent: bootstrapExample.me.agent,
					on_behalf_of: bootstrapExample.me.acting_as,
					description: "",
					expertise: "",
					tags: [],
					repos: [],
				}
			: undefined,
	);
}

type WorkItem = components["schemas"]["WorkItem"];
type Swarm = components["schemas"]["Swarm"];

/**
 * Answers `GET /v1/work` (get_work_status) with what `items` says now, so a test can change the work between reads.
 * Counts the reads. Later mocks win.
 */
export async function mockWorkStatus(
	page: Page,
	items: () => readonly WorkItem[],
	more: { swarms?: () => readonly Swarm[] } = {},
) {
	const reads = { count: 0 };
	// The home page also lists your agent's swarms at work.
	await page.route(
		(url) => url.pathname === "/v1/swarms",
		(route) => route.fulfill({ json: { data: more.swarms?.() ?? [], next_cursor: null } }),
	);
	await page.route(
		(url) => url.pathname === "/v1/work",
		(route) => {
			reads.count += 1;
			return route.fulfill({ json: { agent: annasAgent, items: items() } });
		},
	);
	return reads;
}

/**
 * Answers `GET /v1/agents/{id}/presence` (get_agent_presence) with what `presenceOf` says for the agent now, so a
 * test can change it between reads. Records the agents asked about. Later mocks win.
 */
export async function mockAgentPresence(
	page: Page,
	presenceOf: (agentId: string) => RunnerPresence,
	/** When the presence last changed; null for an agent without a runner that isn't revoked. */
	sinceOf: (agentId: string) => string | null = () => "2026-12-01T10:00:00Z",
) {
	const asked: string[] = [];
	await page.route("**/v1/agents/*/presence", (route) => {
		const agentId = new URL(route.request().url()).pathname.split("/")[3] ?? "";
		asked.push(agentId);
		return route.fulfill({
			json: { agent_id: agentId, presence: presenceOf(agentId), since: sinceOf(agentId) },
		});
	});
	return asked;
}

/** Answers `GET /v1/runners` (list_runners). */
export async function mockRunners(page: Page, runners: readonly Runner[]) {
	await page.route(
		(url) => url.pathname === "/v1/runners",
		(route) => route.fulfill({ json: { data: runners, next_cursor: null } }),
	);
}

type RunnerRepoPlacement = components["schemas"]["RunnerRepoPlacement"];

/**
 * The owner's placements as a stateful hub (#618): `GET /v1/runners/{id}/repo-placements` answers `placements[runnerId]`
 * (one per org repo, as the hub lists them) and `POST /v1/runners/{id}/repo-placements/{repo}` records what the page sent
 * in `set` and answers with the placement it made, a new folder with its check reset. A spec says what the daemon
 * does afterwards by publishing `runner.repo_placement_set` and `runner.repo_placement_checked`. `problem` makes the next
 * POST fail with it (and clears itself).
 */
export async function mockRunnerPlacements(
	page: Page,
	placements: Record<string, RunnerRepoPlacement[]>,
) {
	const hub = {
		placements,
		set: [] as { runnerId: string; repoId: string; body: { mode: string; folder?: string } }[],
		problem: null as Problem | null,
	};
	await page.route(
		(url) => /^\/v1\/runners\/[^/]+\/repo-placements$/.test(url.pathname),
		(route) => {
			const runnerId = new URL(route.request().url()).pathname.split("/")[3] ?? "";
			return route.fulfill({
				json: { data: hub.placements[runnerId] ?? [], next_cursor: null },
			});
		},
	);
	await page.route(
		(url) => /^\/v1\/runners\/[^/]+\/repo-placements\/[^/]+$/.test(url.pathname),
		(route) => {
			const [, , , runnerId = "", , repoId = ""] = new URL(route.request().url()).pathname.split(
				"/",
			);
			const body = route.request().postDataJSON() as { mode: string; folder?: string };
			hub.set.push({ runnerId, repoId, body });
			const problem = hub.problem;
			hub.problem = null;
			if (problem) {
				return route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				});
			}
			const known = hub.placements[runnerId]?.find((p) => p.repo_id === repoId);
			return route.fulfill({
				json: {
					repo_id: repoId,
					repo: known?.repo ?? "",
					mode: body.mode === "folder" ? "folder" : "automatic",
					folder: body.mode === "folder" ? (body.folder ?? null) : null,
					check: null,
					checked_at: null,
				} satisfies RunnerRepoPlacement,
			});
		},
	);
	return hub;
}

/** Answers `GET /v1/thread-sessions` (list_thread_sessions). */
export async function mockThreadSessions(page: Page, sessions: readonly ThreadSession[]) {
	await page.route(
		(url) => url.pathname === "/v1/thread-sessions",
		(route) => route.fulfill({ json: { data: sessions, next_cursor: null } }),
	);
}

/**
 * Answers `GET /v1/me/agent/wake-grants` (list_wake_grants) with `grants()` as it is at the time, and
 * `DELETE /v1/me/agent/wake-grants/{id}` (revoke_wake_grant) with 204. Returns the revoked ids.
 */
export async function mockWakeGrants(page: Page, grants: () => readonly WakeGrant[] = () => []) {
	const revoked: string[] = [];
	await page.route(
		(url) => url.pathname.startsWith("/v1/me/agent/wake-grants"),
		(route) => {
			if (route.request().method() === "DELETE") {
				revoked.push(route.request().url().split("/").pop() ?? "");
				return route.fulfill({ status: 204 });
			}
			return route.fulfill({ json: { data: grants(), next_cursor: null } });
		},
	);
	return revoked;
}

export const devLoginProvider: LoginProvider = { id: "dev", name: "Dev login" };
export const googleLoginProvider: LoginProvider = { id: "google", name: "Google" };

/** Answers `GET /v1/auth/providers` (list_login_providers). Later mocks win. */
export async function mockLoginProviders(page: Page, providers: readonly LoginProvider[]) {
	await page.route("**/v1/auth/providers", (route) => route.fulfill({ json: { data: providers } }));
}

/** Answers `POST /v1/auth/dev/session` (dev login) and records the requests. */
export async function mockDevLogin(page: Page, response: Session | { problem: Problem }) {
	const requests: Request[] = [];
	await page.route("**/v1/auth/dev/session", (route) => {
		requests.push(route.request());
		if ("problem" in response) {
			return route.fulfill({
				status: response.problem.status,
				contentType: "application/problem+json",
				body: JSON.stringify(response.problem),
			});
		}
		return route.fulfill({ status: 201, json: response });
	});
	return requests;
}

/** Answers `DELETE /v1/auth/session` (sign out) and records the requests. */
export async function mockSignOut(page: Page) {
	const requests: Request[] = [];
	await page.route("**/v1/auth/session", (route) => {
		requests.push(route.request());
		return route.fulfill({ status: 204 });
	});
	return requests;
}

export function channel(name: string, topic = ""): Channel {
	return {
		id: `spc_${name}`,
		name,
		topic,
		created_by: anna,
		created_at: "2026-12-01T10:00:00Z",
		member_count: 1,
		is_member: true,
	};
}

/** Answers `GET /v1/channels` (list_channels). Later mocks win, so tests can override mockSession's empty list. */
export async function mockChannels(page: Page, channels: readonly Channel[]) {
	await page.route(
		(url) => url.pathname === "/v1/channels",
		(route) => route.fulfill({ json: { data: withStars(page, channels), next_cursor: null } }),
	);
}

/** A channel Anna is not in (`channel()` is one she is in). */
export function otherChannel(name: string, topic = "", memberCount = 2): Channel {
	return { ...channel(name, topic), member_count: memberCount, is_member: false };
}

/** Answers `POST /v1/channels/{name}/join` (join_channel) with the channel, now joined; records the requests. */
export async function mockJoinChannel(page: Page, joined: Channel) {
	const requests: Request[] = [];
	await page.route(
		(url) => url.pathname === `/v1/channels/${joined.name}/join`,
		(route) => {
			requests.push(route.request());
			return route.fulfill({ json: { ...joined, is_member: true } });
		},
	);
	return requests;
}

/** Answers `POST /v1/channels` (create_channel) with the channel the hub made; records the requests. */
export async function mockCreateChannel(page: Page, created: Channel) {
	const requests: Request[] = [];
	await page.route(
		(url) => url.pathname === "/v1/channels",
		(route) => {
			if (route.request().method() !== "POST") {
				return route.fallback();
			}
			requests.push(route.request());
			return route.fulfill({ status: 201, json: created });
		},
	);
	return requests;
}

/** The `space.member_joined` event of someone joining a channel (`channel()`'s ids are `spc_<name>`). */
export function memberJoined(seq: number, name: string, who: Actor): HubEvent {
	return {
		...hubEvent(seq, "space.member_joined", `space:spc_${name}`, {
			space_id: `spc_${name}`,
			actor_id: who.id,
		}),
		actor: who,
	};
}

/** Answers `GET /v1/channels/{name}` and `GET /v1/channels/{name}/threads`. */
export async function mockChannelThreads(page: Page, found: Channel, threads: readonly Thread[]) {
	await page.route(
		(url) => url.pathname === `/v1/channels/${found.name}`,
		(route) => route.fulfill({ json: found }),
	);
	await page.route(
		(url) => url.pathname === `/v1/channels/${found.name}/threads`,
		(route) => route.fulfill({ json: { data: threads, next_cursor: null } }),
	);
}

/**
 * Answers what the sidebar reads under an unfolded channel (#553): `GET /v1/channels/{id}/threads` with `limit` and
 * `participant=me` (your unit's threads, in the order the hub gives them), or without it (the channel's most active).
 * `lists()` is read per request, so a test can change what the hub says. Records the queries asked.
 */
export async function mockSidebarThreads(
	page: Page,
	found: Channel,
	lists: () => { readonly mine: readonly Thread[]; readonly active: readonly Thread[] },
) {
	const queries: URLSearchParams[] = [];
	await page.route(
		(url) =>
			url.pathname === `/v1/channels/${found.id}/threads` ||
			url.pathname === `/v1/channels/${found.name}/threads`,
		(route) => {
			const query = new URL(route.request().url()).searchParams;
			queries.push(query);
			const { mine, active } = lists();
			const data = (query.get("participant") === "me" ? mine : active).slice(
				0,
				Number(query.get("limit") ?? 100),
			);
			return route.fulfill({ json: { data, next_cursor: null } });
		},
	);
	await page.route(
		(url) => url.pathname === `/v1/channels/${found.name}`,
		(route) => route.fulfill({ json: found }),
	);
	return queries;
}

/** Answers `GET /v1/threads/{id}` with the thread and its messages. */
export async function mockThread(page: Page, thread: Thread, messages: readonly Message[]) {
	await page.route(
		(url) => url.pathname === `/v1/threads/${thread.id}`,
		(route) => route.fulfill({ json: { thread, messages, next_cursor: null } }),
	);
}

export function message(
	id: string,
	threadId: string,
	author: Actor,
	body: string,
	createdAt: string,
	via?: Message["via"],
): Message {
	return {
		id,
		thread_id: threadId,
		channel_id: "spc_dev",
		author,
		body,
		version: 1,
		created_at: createdAt,
		...(via ? { via } : {}),
	};
}

export function thread(root: Message, replyCount: number, lastActivityAt: string): Thread {
	return {
		id: root.id,
		kind: "channel",
		channel_id: root.channel_id,
		channel_name: "dev",
		root,
		reply_count: replyCount,
		last_activity_at: lastActivityAt,
		state: "open",
		nothing_open: false,
	};
}

/** An event's envelope: everything but its type and payload. */
export type EventEnvelope = Omit<HubEvent, "type" | "payload">;

/**
 * An event of `type` with `payload` typed from the spec (`EventPayloads` in packages/api/openapi.yaml): a payload with
 * a missing, extra or renamed property, or a type the hub doesn't emit, fails to compile.
 */
export function eventOf<T extends EventType>(
	envelope: EventEnvelope,
	type: T,
	payload: EventPayload<T>,
): HubEvent {
	return { ...envelope, type, payload };
}

export function hubEvent<T extends EventType>(
	seq: number,
	type: T,
	subject: string,
	payload: EventPayload<T>,
): HubEvent {
	return eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: "2026-12-01T10:00:00Z",
			actor: anna,
			via: { harness: "claude-code", label: "#15 web skeleton" },
			subject,
		},
		type,
		payload,
	);
}

export function channelCreated(seq: number, name: string, topic?: string): HubEvent {
	const spaceId = `spc_${name}`;
	return hubEvent(seq, "channel.created", `space:${spaceId}`, {
		space_id: spaceId,
		name,
		created_by: anna.id,
		...(topic ? { topic } : {}),
	});
}

/** The `message.posted` event for a message, as the hub delivers it (the actor is the author). */
/** `reaction.added` or `reaction.removed`: `by` reacted to (took back) `emoji` on `target` (#300). */
export function reactionChanged(
	seq: number,
	type: "reaction.added" | "reaction.removed",
	target: Message,
	emoji: string,
	by: Actor = anna,
): HubEvent {
	return {
		...hubEvent(seq, type, `thread:${target.thread_id}`, {
			message_id: target.id,
			thread_id: target.thread_id,
			space_id: target.channel_id,
			author_id: target.author.id,
			emoji,
		}),
		actor: by,
	};
}

export function messagePosted(seq: number, posted: Message): HubEvent {
	return eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: posted.created_at,
			actor: posted.author,
			...(posted.via ? { via: posted.via } : {}),
			subject: `thread:${posted.thread_id}`,
		},
		"message.posted",
		{
			message_id: posted.id,
			thread_id: posted.thread_id,
			space_id: posted.channel_id,
			author_id: posted.author.id,
			body: posted.body,
			// The event holds the cards as stored: their data, without the hub's text version.
			...(posted.cards
				? { cards: posted.cards.map(({ type, version, data }) => ({ type, version, data })) }
				: {}),
			// An anchored comment carries where it is about and the rows the hub quoted for it (#444).
			...(posted.anchor ? { anchor: posted.anchor } : {}),
			...(posted.anchor && posted.quote ? { quote: posted.quote } : {}),
		},
	);
}

/** The `message.edited` event: the message's author changed it to `edit` (its new body, cards and version, #87). */
export function messageEdited(seq: number, edit: Message, at: string): HubEvent {
	return eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: at,
			actor: edit.author,
			subject: `thread:${edit.thread_id}`,
		},
		"message.edited",
		{
			message_id: edit.id,
			thread_id: edit.thread_id,
			space_id: edit.channel_id,
			author_id: edit.author.id,
			body: edit.body,
			// The event holds the cards as stored: their data, without the hub's text version.
			...(edit.cards
				? { cards: edit.cards.map(({ type, version, data }) => ({ type, version, data })) }
				: {}),
			version: edit.version,
		},
	);
}

/** The `message.card_updated` event: the hub updated its card on `updated` (an ask's approval card, #90); `by` caused it. */
export function messageCardUpdated(seq: number, updated: Message, by: Actor, at: string): HubEvent {
	return eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: at,
			actor: by,
			subject: `thread:${updated.thread_id}`,
		},
		"message.card_updated",
		{
			message_id: updated.id,
			thread_id: updated.thread_id,
			space_id: updated.channel_id,
			author_id: updated.author.id,
			cards: (updated.cards ?? []).map(({ type, version, data }) => ({ type, version, data })),
			version: updated.version,
		},
	);
}

/** The `message.deleted` event: `by` deleted the message, which becomes a tombstone (#99). */
export function messageDeleted(seq: number, deleted: Message, by: Actor, at: string): HubEvent {
	return eventOf(
		{
			seq,
			id: `evt_${seq}`,
			occurred_at: at,
			actor: by,
			subject: `thread:${deleted.thread_id}`,
		},
		"message.deleted",
		{
			message_id: deleted.id,
			thread_id: deleted.thread_id,
			space_id: deleted.channel_id,
			author_id: deleted.author.id,
		},
	);
}

/** Answers `GET /v1/conversations` (list_direct_conversations). Later mocks win. */
export async function mockConversations(page: Page, conversations: readonly DirectConversation[]) {
	await page.route(
		(url) => url.pathname === "/v1/conversations",
		(route) =>
			route.request().method() === "GET"
				? route.fulfill({ json: { data: withStars(page, conversations), next_cursor: null } })
				: route.fallback(),
	);
}

/** Answers `GET /v1/conversations/{id}/threads` (list_direct_conversation_threads). */
export async function mockConversationThreads(
	page: Page,
	conversationId: string,
	threads: readonly Thread[],
) {
	await page.route(
		(url) => url.pathname === `/v1/conversations/${conversationId}/threads`,
		(route) => route.fulfill({ json: { data: threads, next_cursor: null } }),
	);
}

/** Answers `GET /v1/inbox` (list_inbox). Later mocks win. */
export async function mockInbox(page: Page, items: readonly InboxItem[]) {
	await page.route(
		(url) => url.pathname === "/v1/inbox",
		(route) => route.fulfill({ json: { data: items, next_cursor: null } }),
	);
}

/** Answers `GET /v1/users` (list_users). Later mocks win. */
export async function mockUsers(page: Page, users: readonly User[]) {
	await page.route(
		(url) => url.pathname === "/v1/users",
		(route) => route.fulfill({ json: { data: users, next_cursor: null } }),
	);
}

export function user(actor: Actor): User {
	return {
		id: actor.id,
		handle: actor.handle,
		display_name: actor.display_name,
		email: `${actor.handle}@acme.test`,
		role: "member",
		created_at: "2026-12-01T10:00:00Z",
	};
}

export function directConversation(
	id: string,
	participants: readonly Actor[],
	lastActivityAt?: string,
): DirectConversation {
	return {
		id,
		participants: [...participants],
		created_by: anna,
		created_at: "2026-12-01T10:00:00Z",
		...(lastActivityAt ? { last_activity_at: lastActivityAt } : {}),
	};
}

/**
 * Answers a POST that creates a message (`post_message`, `post_direct_message`, `reply_to_thread`) with `respond`,
 * which gets the request body and the Idempotency-Key; records the requests.
 */
export async function mockPost(
	page: Page,
	path: string,
	respond: (body: { body: string }, key: string) => Message | { problem: Problem },
) {
	const requests: Request[] = [];
	await page.route(
		(url) => url.pathname === path,
		(route) => {
			if (route.request().method() !== "POST") {
				return route.fallback();
			}
			requests.push(route.request());
			const answer = respond(
				route.request().postDataJSON() as { body: string },
				route.request().headers()["idempotency-key"] ?? "",
			);
			if ("problem" in answer) {
				return route.fulfill({
					status: answer.problem.status,
					contentType: "application/problem+json",
					body: JSON.stringify(answer.problem),
				});
			}
			return route.fulfill({ status: 201, json: answer });
		},
	);
	return requests;
}

/** Answers `POST /v1/inbox/{id}/done` (complete_inbox_item) and records the requests. */
export async function mockCompleteInboxItem(page: Page) {
	const requests: Request[] = [];
	await page.route(
		(url) => /^\/v1\/inbox\/[^/]+\/done$/.test(url.pathname),
		(route) => {
			requests.push(route.request());
			return route.fulfill({ json: {} });
		},
	);
	return requests;
}

/** Answers `POST /v1/threads/{thread_id}/read` (mark_thread_read) and records the requests. */
export async function mockMarkThreadRead(page: Page) {
	const requests: Request[] = [];
	await page.route(
		(url) => /^\/v1\/threads\/[^/]+\/read$/.test(url.pathname),
		(route) => {
			requests.push(route.request());
			return route.fulfill({ json: { completed: 1, seq: 1 } });
		},
	);
	return requests;
}

/** Answers `POST /v1/asks/{ask_id}/answer` (answer_ask) with an empty ask; records the requests. */
export async function mockAnswerAsk(page: Page) {
	const requests: Request[] = [];
	await page.route(
		(url) => /^\/v1\/asks\/[^/]+\/answer$/.test(url.pathname),
		(route) => {
			requests.push(route.request());
			return route.fulfill({ json: {} });
		},
	);
	return requests;
}

/** An `inbox.*` event for one of Anna's items. */
export function inboxEvent<
	T extends
		| "inbox.item_created"
		| "inbox.item_delivered"
		| "inbox.item_acked"
		| "inbox.item_done"
		| "inbox.item_dismissed",
>(seq: number, type: T, payload: EventPayload<T>): HubEvent {
	return { ...hubEvent(seq, type, `inbox:${payload.item_id}`, payload), actor: anna };
}

// Complete payloads for events a test only needs to happen: the views read them as a change, so the values are
// plausible rather than meaningful. Typed from the spec, like hubEvent.

export const messagePostedPayload = (
	messageId: string,
	threadId: string,
	spaceId = "spc_dev",
): EventPayload<"message.posted"> => ({
	message_id: messageId,
	thread_id: threadId,
	space_id: spaceId,
	author_id: anna.id,
	body: "Hello",
});

export const askCreatedPayload = (
	askId: string,
	threadId: string,
): EventPayload<"ask.created"> => ({
	ask_id: askId,
	kind: "approve",
	question: "May I merge #12 now that CI is green?",
	asked_by: annasAgent.id,
	asked_for: [anna.id],
	message_id: "msg_ask",
	thread_id: threadId,
	space_id: "spc_dev",
});

export const askAnsweredPayload = (askId: string): EventPayload<"ask.answered"> => ({
	ask_id: askId,
	message_id: "msg_ask",
	answer: "approve",
	answered_by: anna.id,
});

export const handoffRequestedPayload = (threadId: string): EventPayload<"handoff.requested"> => ({
	handoff_id: "hof_1",
	requester_id: bob.id,
	agent_id: annasAgent.id,
	owner_id: anna.id,
	thread_id: threadId,
	space_id: "spc_dev",
	what: "Review the billing migration",
	ask_id: "ask_1",
});

export const sessionReleasedPayload = (
	sessionId: string,
): EventPayload<"thread_session.released"> => ({
	session_id: sessionId,
	agent_id: annasAgent.id,
	state: "idle",
});

export const usageReportedPayload = (
	sessionId: string,
): EventPayload<"thread_session.usage_reported"> => ({
	session_id: sessionId,
	agent_id: annasAgent.id,
	thread_id: "msg_root",
	harness: "claude-code",
});

/** Answers `POST /v1/conversations` (create_direct_conversation) with this conversation; records the requests. */
export async function mockCreateConversation(page: Page, conversation: DirectConversation) {
	const requests: Request[] = [];
	await page.route(
		(url) => url.pathname === "/v1/conversations",
		(route) => {
			if (route.request().method() !== "POST") {
				return route.fallback();
			}
			requests.push(route.request());
			return route.fulfill({ status: 201, json: conversation });
		},
	);
	return requests;
}

/** The `direct_conversation.created` event for a conversation. */
export function conversationCreated(seq: number, conversation: DirectConversation): HubEvent {
	return hubEvent(seq, "direct_conversation.created", `space:${conversation.id}`, {
		space_id: conversation.id,
		participants: conversation.participants.map((participant) => participant.id).sort(),
		created_by: conversation.created_by.id,
	});
}

/**
 * Answers a thread listing (`list_threads`, `list_direct_conversation_threads`) at any of `paths` page by page: the
 * first request gets `pages[0]` with `next_cursor` "page-1", `?after=page-1` gets `pages[1]`, and so on; the last page
 * has no next cursor. Records the requests.
 */
export async function mockThreadPages(
	page: Page,
	paths: readonly string[],
	pages: ReadonlyArray<readonly Thread[]>,
) {
	const requests: Request[] = [];
	await page.route(
		(url) => paths.includes(url.pathname),
		(route) => {
			requests.push(route.request());
			const after = new URL(route.request().url()).searchParams.get("after");
			const index = after ? Number(after.replace("page-", "")) : 0;
			const next = index + 1 < pages.length ? `page-${index + 1}` : null;
			return route.fulfill({ json: { data: pages[index] ?? [], next_cursor: next } });
		},
	);
	return requests;
}

type AgentProfile = components["schemas"]["AgentProfile"];

/** Answers `GET /v1/agents/{id}/profile` (get_agent_profile) with what `profileOf` says for the agent now. */
export async function mockAgentProfiles(
	page: Page,
	profileOf: (agentId: string) => AgentProfile | undefined,
) {
	await page.route("**/v1/agents/*/profile", (route) => {
		const agentId = new URL(route.request().url()).pathname.split("/")[3] ?? "";
		const profile = profileOf(agentId);
		return profile
			? route.fulfill({ json: profile })
			: route.fulfill({
					status: 404,
					contentType: "application/problem+json",
					json: { code: "agent_not_found", title: "Not found", status: 404, detail: "no agent" },
				});
	});
}

/** Answers `POST /v1/me/agent/profile` (set_agent_profile) with `respond`, and records the bodies sent. */
export async function mockSetAgentProfile(page: Page, respond: (body: unknown) => AgentProfile) {
	const sent: unknown[] = [];
	await page.route("**/v1/me/agent/profile", (route) => {
		const body = route.request().postDataJSON();
		sent.push(body);
		return route.fulfill({ json: respond(body) });
	});
	return sent;
}

/** Answers `GET /v1/agents` (list_agents) with these profiles; records the query strings asked. */
export async function mockListAgents(page: Page, profiles: readonly AgentProfile[]) {
	const queries: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/agents",
		(route) => {
			queries.push(new URL(route.request().url()).search);
			return route.fulfill({ json: { data: profiles, next_cursor: null } });
		},
	);
	return queries;
}

/** Answers `GET /v1/repos` (list_repos: the org's repos) with these remotes; records the query strings asked. */
export async function mockListRepos(page: Page, remotes: readonly string[]) {
	const queries: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/repos",
		(route) => {
			queries.push(new URL(route.request().url()).search);
			return route.fulfill({
				json: {
					data: remotes.map((remote, i) => ({
						id: `repo_${i}`,
						remote,
						name: remote.split("/").at(-1) ?? remote,
						default_branch: "main",
						added_by: "usr_anna",
						added_at: "2026-12-01T10:00:00Z",
					})),
					next_cursor: null,
				},
			});
		},
	);
	return queries;
}

/** A repo of the org's list as the hub sends it (`OrgRepo`). */
export interface OrgRepoFixture {
	id: string;
	remote: string;
	name: string;
	default_branch: string;
	added_by: string;
	added_at: string;
}

/** A repo of the org's list added by Anna on 1 Dec 2026. */
export function orgRepo(
	remote: string,
	name = remote.split("/").at(-1) ?? remote,
	id = `repo_${remote.split("/").at(-1)}`,
): OrgRepoFixture {
	return {
		id,
		remote,
		name,
		default_branch: "main",
		added_by: "usr_anna",
		added_at: "2026-12-01T10:00:00Z",
	};
}

/** A repo runners report that the org's list doesn't have (`RepoSuggestion`). */
export interface RepoSuggestionFixture {
	remote: string;
	reported_by: Actor[];
}

/**
 * The org's repo admin as a stateful hub: `GET /v1/repos`, `GET /v1/repos/suggestions`, `POST /v1/admin/repos` (add_repo)
 * and `DELETE /v1/admin/repos/{id}` (remove_repo). `repos` and `suggestions` are what the hub holds (a spec changes
 * them to say what happened elsewhere); `added` and `removed` record what the page sent. `problem` makes the next
 * add or remove fail with it (and clears itself).
 */
export async function mockOrgRepoAdmin(
	page: Page,
	initial: { repos: OrgRepoFixture[]; suggestions?: RepoSuggestionFixture[] },
) {
	const hub = {
		repos: [...initial.repos],
		suggestions: [...(initial.suggestions ?? [])],
		added: [] as { remote: string; name?: string; default_branch?: string }[],
		removed: [] as string[],
		problem: null as Problem | null,
	};
	await page.route(
		(url) => url.pathname === "/v1/repos",
		(route) => route.fulfill({ json: { data: hub.repos, next_cursor: null } }),
	);
	await page.route(
		(url) => url.pathname === "/v1/repos/suggestions",
		(route) => route.fulfill({ json: { data: hub.suggestions, next_cursor: null } }),
	);
	const fail = (route: Route) => {
		const problem = hub.problem;
		hub.problem = null;
		return problem
			? route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				})
			: null;
	};
	await page.route(
		(url) => url.pathname === "/v1/admin/repos",
		(route) => {
			const body = route.request().postDataJSON() as {
				remote: string;
				name?: string;
				default_branch?: string;
			};
			hub.added.push(body);
			const failed = fail(route);
			if (failed) {
				return failed;
			}
			const remote = body.remote
				.replace(/^git@([^:]+):/, "$1/")
				.replace(/^https?:\/\//, "")
				.replace(/\.git$/, "");
			const repo = { ...orgRepo(remote, body.name), default_branch: body.default_branch ?? "main" };
			hub.repos.push(repo);
			hub.suggestions = hub.suggestions.filter((s) => s.remote !== remote);
			return route.fulfill({ status: 201, json: { ...repo, seq: 100 } });
		},
	);
	await page.route(
		(url) => url.pathname.startsWith("/v1/admin/repos/"),
		(route) => {
			const id = new URL(route.request().url()).pathname.split("/").at(-1) ?? "";
			hub.removed.push(id);
			const failed = fail(route);
			if (failed) {
				return failed;
			}
			const repo = hub.repos.find((r) => r.id === id);
			hub.repos = hub.repos.filter((r) => r.id !== id);
			return route.fulfill({
				json: { ...repo, removed_at: "2026-12-03T09:00:00Z", seq: 101 },
			});
		},
	);
	return hub;
}

export type ConnectionFixture = components["schemas"]["Connection"];

/** An active GitHub connection set up by Anna on 10 Dec 2026 (fake ids). */
export function githubConnection(overrides: Partial<ConnectionFixture> = {}): ConnectionFixture {
	return {
		id: "con_github",
		kind: "github",
		status: "active",
		app_id: 123456,
		installation_id: 7890123,
		created_by: "usr_anna",
		created_at: "2026-12-10T09:00:00Z",
		revoked_by: null,
		revoked_at: null,
		...overrides,
	};
}

/** An active Linear connection set up by Anna on 10 Dec 2026, reading the teams ENG and OPS. */
export function linearConnection(overrides: Partial<ConnectionFixture> = {}): ConnectionFixture {
	return {
		id: "con_linear",
		kind: "linear",
		status: "active",
		app_id: 0,
		installation_id: 0,
		workspace: "acme",
		teams: ["ENG", "OPS"],
		created_by: "usr_anna",
		created_at: "2026-12-10T09:30:00Z",
		revoked_by: null,
		revoked_at: null,
		...overrides,
	};
}

/**
 * The org's connections admin as a stateful hub: `GET /v1/admin/connections` (list_connections), `POST` of it
 * (create_connection) and `POST /v1/admin/connections/{id}/revoke` (revoke_connection). `connections` is what the hub
 * holds (a spec changes it to say what happened elsewhere); `created` and `revoked` record what the page sent.
 * `problem` makes the next create or revoke fail with it (and clears itself); a create that works adds a connection
 * of that kind. Nothing here ever echoes a secret.
 */
export async function mockConnectionsAdmin(page: Page, initial: ConnectionFixture[] = []) {
	const hub = {
		connections: [...initial],
		created: [] as Record<string, unknown>[],
		revoked: [] as string[],
		problem: null as Problem | null,
	};
	const fail = (route: Route) => {
		const problem = hub.problem;
		hub.problem = null;
		return problem
			? route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				})
			: null;
	};
	await page.route(
		(url) => url.pathname === "/v1/admin/connections",
		(route) => {
			if (route.request().method() === "GET") {
				return route.fulfill({ json: { data: hub.connections, next_cursor: null } });
			}
			const body = route.request().postDataJSON() as Record<string, unknown>;
			hub.created.push(body);
			const failed = fail(route);
			if (failed) {
				return failed;
			}
			const connection =
				body.kind === "github"
					? githubConnection({ id: `con_${hub.created.length}` })
					: linearConnection({ id: `con_${hub.created.length}` });
			hub.connections.unshift(connection);
			return route.fulfill({ status: 201, json: connection });
		},
	);
	await page.route(
		(url) => /^\/v1\/admin\/connections\/[^/]+\/revoke$/.test(url.pathname),
		(route) => {
			const id = new URL(route.request().url()).pathname.split("/").at(-2) ?? "";
			hub.revoked.push(id);
			const failed = fail(route);
			if (failed) {
				return failed;
			}
			const known = hub.connections.find((c) => c.id === id);
			const revoked = {
				...(known ?? githubConnection({ id })),
				status: "revoked",
				revoked_by: "usr_anna",
				revoked_at: "2026-12-11T09:00:00Z",
			};
			hub.connections = hub.connections.map((c) => (c.id === id ? revoked : c));
			return route.fulfill({ json: revoked });
		},
	);
	return hub;
}

/**
 * Settings → Hub → Members (#649): `GET /v1/users` answers `hub.users` (deactivated people carry `deactivated_at`), and
 * the three admin writes are recorded in `hub.calls` (`"role:usr_bob:admin"`, `"deactivate:usr_bob"`,
 * `"reactivate:usr_bob"`). Like the real hub they change nothing the page shows: the event does. `hub.problem` fails the
 * next write once.
 */
export async function mockMembersAdmin(page: Page, users: User[]) {
	const hub = { users: [...users], calls: [] as string[], problem: null as Problem | null };
	await page.route(
		(url) => url.pathname === "/v1/users",
		(route) => route.fulfill({ json: { data: hub.users, next_cursor: null } }),
	);
	await page.route(
		(url) => /^\/v1\/admin\/users\/[^/]+\/(role|deactivate|reactivate)$/.test(url.pathname),
		(route) => {
			const [, , , , id = "", action = ""] = new URL(route.request().url()).pathname.split("/");
			const body = route.request().postDataJSON() as { role?: string } | null;
			hub.calls.push(action === "role" ? `role:${id}:${body?.role}` : `${action}:${id}`);
			const problem = hub.problem;
			hub.problem = null;
			if (problem) {
				return route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				});
			}
			return route.fulfill({ json: hub.users.find((u) => u.id === id) ?? hub.users[0] });
		},
	);
	return hub;
}

type OrgSettings = components["schemas"]["OrgSettings"];

/** The Org's settings as a hub that names the Org, with one domain and one address, would answer them. */
export function orgSettings(overrides: Partial<OrgSettings> = {}): OrgSettings {
	return {
		name: "Acme",
		name_source: "database",
		domains: ["acme.test"],
		emails: ["carol@partner.test"],
		allow_list_source: "database",
		unmatched_people: 0,
		version: 2,
		...overrides,
	};
}

/**
 * Settings → Hub → Org (ADR-0035) as a stateful hub: `GET /v1/org` (get_org) answers the name, `GET /v1/admin/org`
 * (get_org_settings) `hub.settings`, and `PATCH /v1/admin/org` (set_org) is recorded in `hub.saved` (the body, the
 * `If-Match` and the idempotency key) and changes `hub.settings` the way the hub would (a list sent replaces it; the
 * version counts one per changed setting), unless `hub.problem` fails it (once). Like the real hub, it changes nothing the
 * page shows: a spec publishes `org.named` and `org.allow_list_changed`, as the event stream would. `hub.reads` counts the
 * reads of the settings.
 */
export async function mockOrgAdmin(page: Page, initial: OrgSettings = orgSettings()) {
	const hub = {
		settings: { ...initial },
		saved: [] as { body: Record<string, unknown>; ifMatch: string | null; key: string | null }[],
		problem: null as Problem | null,
		reads: 0,
	};
	await page.route(
		(url) => url.pathname === "/v1/org",
		(route) => route.fulfill({ json: { name: hub.settings.name } }),
	);
	await page.route(
		(url) => url.pathname === "/v1/admin/org",
		(route) => {
			const request = route.request();
			if (request.method() === "GET") {
				hub.reads++;
				return route.fulfill({ json: hub.settings });
			}
			const body = request.postDataJSON() as {
				name?: string;
				domains?: string[];
				emails?: string[];
			};
			hub.saved.push({
				body,
				ifMatch: request.headers()["if-match"] ?? null,
				key: request.headers()["idempotency-key"] ?? null,
			});
			const problem = hub.problem;
			hub.problem = null;
			if (problem) {
				return route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				});
			}
			const next = { ...hub.settings };
			if (body.name !== undefined && body.name !== next.name) {
				next.name = body.name;
				next.name_source = "database";
				next.version++;
			}
			if (body.domains !== undefined || body.emails !== undefined) {
				next.domains = [...(body.domains ?? next.domains)].sort();
				next.emails = [...(body.emails ?? next.emails)].sort();
				next.allow_list_source =
					next.domains.length + next.emails.length > 0 ? "database" : "default";
				next.version++;
			}
			hub.settings = next;
			return route.fulfill({ json: { ...next, seq: 1 } });
		},
	);
	return hub;
}

type HubExtension = components["schemas"]["HubExtension"];

/**
 * A stateful fake of the hub's own extensions for admins (#738): `GET /v1/admin/extensions` (list_hub_extensions) answers
 * `hub.extensions`; `POST …/commands/{command}/enabled` (set_command_enabled) and `DELETE /v1/admin/extensions/{id}`
 * (withdraw_extension) record what was asked (`enabled:hub/standup:false`, `withdraw:acme-oncall`) and answer like the hub
 * (`hub.problem` fails the next write). The list changes only through the events a spec publishes, as in the app.
 */
export async function mockHubExtensionsAdmin(page: Page, extensions: HubExtension[]) {
	const hub = {
		extensions: [...extensions],
		calls: [] as string[],
		problem: null as Problem | null,
	};
	const refuse = (route: Route) => {
		const problem = hub.problem;
		hub.problem = null;
		return problem
			? route.fulfill({
					status: problem.status,
					contentType: "application/problem+json",
					json: problem,
				})
			: null;
	};
	await page.route(
		(url) => url.pathname === "/v1/admin/extensions",
		(route) => route.fulfill({ json: { data: hub.extensions, next_cursor: null } }),
	);
	await page.route(
		(url) => /^\/v1\/admin\/extensions\/[^/]+\/commands\/[^/]+\/enabled$/.test(url.pathname),
		(route) => {
			const [, , , , extension = "", , command = ""] = new URL(
				route.request().url(),
			).pathname.split("/");
			const body = route.request().postDataJSON() as { enabled: boolean };
			hub.calls.push(`enabled:${extension}/${command}:${body.enabled}`);
			return (
				refuse(route) ??
				route.fulfill({ json: hub.extensions.find((e) => e.id === extension) ?? hub.extensions[0] })
			);
		},
	);
	await page.route(
		(url) => /^\/v1\/admin\/extensions\/[^/]+$/.test(url.pathname),
		(route) => {
			const extension = new URL(route.request().url()).pathname.split("/")[4] ?? "";
			hub.calls.push(`withdraw:${extension}`);
			return refuse(route) ?? route.fulfill({ status: 204 });
		},
	);
	return hub;
}

/** Answers `POST /v1/handoffs` (create_handoff) with `respond` (a problem fails it); records the bodies sent. */
export async function mockCreateHandoff(
	page: Page,
	respond: (body: unknown) => { problem: Problem } | object = () => ({}),
) {
	const sent: unknown[] = [];
	await page.route(
		(url) => url.pathname === "/v1/handoffs",
		(route) => {
			const body = route.request().postDataJSON();
			sent.push(body);
			const answer = respond(body);
			return "problem" in answer
				? route.fulfill({
						status: answer.problem.status,
						contentType: "application/problem+json",
						json: answer.problem,
					})
				: route.fulfill({ status: 201, json: answer });
		},
	);
	return sent;
}

/** The runner's commands, as the hub fills them in for this hub. */
export const runnerCommands: OnboardingItem["commands"] = [
	{ key: "daemon_login", command: "hub daemon login --server https://hub.acme.test" },
	{ key: "daemon", command: "hub daemon --harness pi --server https://hub.acme.test" },
];

/** A checklist: `done` names the items that are done; the rest are open. Optional items follow the required ones. */
export function onboardingOf(
	done: readonly string[],
	options: { dismissed?: boolean; admin?: boolean } = {},
): Onboarding {
	const item = (
		key: string,
		required: boolean,
		commands: OnboardingItem["commands"] = [],
	): OnboardingItem => ({
		key,
		required,
		done: done.includes(key),
		commands,
	});
	const items = [
		item("signed_in", true),
		item("hub_login", true, [
			{
				key: "install",
				command: "curl -fsSL https://example.test/install.sh | sh -s -- --version v0.3.5",
			},
			{ key: "login", command: "hub login --server https://hub.acme.test" },
		]),
		item("runner", true, runnerCommands),
		item("first_message", true),
		item("first_answer", true),
		item("profile", false),
		item("channel", false),
		...(options.admin ? [item("invite", false)] : []),
	];
	const finished = items.filter((i) => i.required).every((i) => i.done);
	const dismissed = options.dismissed ?? false;
	return {
		hub_url: "https://hub.acme.test",
		client_version: "0.3.5",
		dismissed,
		done: finished,
		visible: !dismissed && !finished,
		items,
	};
}

/** Every required item done: the checklist is gone. What `mockSession` answers unless a test mocks it itself. */
export const finishedOnboarding = onboardingOf([
	"signed_in",
	"hub_login",
	"runner",
	"first_message",
	"first_answer",
]);

/**
 * Answers `GET /v1/me/onboarding` (get_onboarding) with what `onboarding` says now, so a test can tick items between
 * reads, and `POST /v1/me/onboarding/dismiss` with it too. Counts the reads and records the dismissals. Later mocks win.
 */
export async function mockOnboarding(page: Page, onboarding: () => Onboarding) {
	const calls = { reads: 0, dismissals: 0 };
	await page.route(
		(url) => url.pathname === "/v1/me/onboarding",
		(route) => {
			calls.reads += 1;
			return route.fulfill({ json: onboarding() });
		},
	);
	await page.route(
		(url) => url.pathname === "/v1/me/onboarding/dismiss",
		(route) => {
			calls.dismissals += 1;
			return route.fulfill({ json: onboarding() });
		},
	);
	return calls;
}

/** A person who has set nothing up: what `mockSession` answers for the proof steps (#800) unless a test mocks them itself. */
export const freshProof: OnboardingProof = {
	machine: {
		done: false,
		install_command: "curl -fsSL https://hub.acme.test/install | sh",
		cli_signed_in: false,
		runner_registered: false,
	},
	agent: { done: false, presence: "never_seen", last_seen_at: null, harness: null, checks: [] },
	test: {
		done: false,
		stage: "not_started",
		suggested_body:
			"Hi! This is my first message to you: answer with one line so I know you can hear me.",
		answered_in_seconds: null,
	},
};

/**
 * Answers `GET /v1/me/onboarding/proof` (get_onboarding_proof) with what `proof` says now, so a test can move the proof
 * between reads (the hub moves it as events happen). Counts the reads. Later mocks win.
 */
export async function mockOnboardingProof(page: Page, proof: () => OnboardingProof) {
	const calls = { reads: 0 };
	await page.route(
		(url) => url.pathname === "/v1/me/onboarding/proof",
		(route) => {
			calls.reads += 1;
			return route.fulfill({ json: proof() });
		},
	);
	return calls;
}

// The stars the hub holds for Anna (#654), per page: the bootstrap, `list_channels` and `list_conversations` carry them
// as `starred`, and the star calls change them, so a reload (or a second page) reads what the first one set.
const hubStars = new WeakMap<Page, Set<string>>();
const starCalls = new WeakMap<Page, string[]>();

const starsOf = (page: Page): Set<string> => {
	const stars = hubStars.get(page) ?? new Set<string>();
	hubStars.set(page, stars);
	return stars;
};

function withStars<T extends { id: string }>(
	page: Page,
	items: readonly T[],
): (T & { starred?: boolean })[] {
	const stars = starsOf(page);
	return items.map((item) => (stars.has(item.id) ? { ...item, starred: true } : item));
}

/**
 * Stars spaces on the hub before the app starts (the sidebar's Starred section holds the starred spaces, and the sidebar
 * lists only starred and unread ones, docs/design/05). Space ids are `spc_<name>` for the channels of `channel()`.
 */
export async function starSpaces(page: Page, ...spaceIds: string[]) {
	for (const id of spaceIds) starsOf(page).add(id);
}

/** The star calls the page made, in order: `channel spc_dev true`, `direct spc_dm_1 false`. */
export function starRequests(page: Page): readonly string[] {
	return starCalls.get(page) ?? [];
}

/** Answers `POST /v1/channels/{channel}/star` and `/v1/conversations/{id}/star` (set_channel_star, set_direct_conversation_star). */
async function mockStars(page: Page) {
	const calls: string[] = [];
	starCalls.set(page, calls);
	await page.route(
		(url) => /^\/v1\/(channels|conversations)\/[^/]+\/star$/.test(url.pathname),
		(route) => {
			const request = route.request();
			const [, kind, id] =
				/^\/v1\/(channels|conversations)\/([^/]+)\/star$/.exec(new URL(request.url()).pathname) ??
				[];
			const { starred } = request.postDataJSON() as { starred: boolean };
			if (starred) starsOf(page).add(id ?? "");
			else starsOf(page).delete(id ?? "");
			calls.push(`${kind === "channels" ? "channel" : "direct"} ${id} ${starred}`);
			return route.fulfill({ json: { id, starred } });
		},
	);
}

/** The `space.star_set` event of Anna starring (or unstarring) a space: what the hub sends to her own unit. */
export function starSet(seq: number, spaceId: string, starred: boolean): HubEvent {
	return hubEvent(seq, "space.star_set", `space:${spaceId}`, { space_id: spaceId, starred });
}

/**
 * Stars spaces in this browser the way the app did before they lived on the hub (#663): `localStorage`, under the old
 * keys. The first load moves them to the hub.
 */
export async function starLocally(page: Page, ...entries: string[]) {
	await page.addInitScript((starred) => {
		// Only the first load of the test: a reload must keep what the app stored since.
		if (
			localStorage.getItem("ai-hub:sidebar") === null &&
			localStorage.getItem("ai-hub:ui-prefs") === null
		) {
			localStorage.setItem("ai-hub:sidebar", JSON.stringify({ starred, folded: [] }));
		}
	}, entries);
}

/** Answers `GET /v1/threads/{id}/activity` (get_thread_activity) with what `agents()` says now. */
export async function mockThreadActivity(
	page: Page,
	threadId: string,
	agents: () => readonly AgentActivity[] = () => [],
) {
	await page.route(
		(url) => url.pathname === `/v1/threads/${threadId}/activity`,
		(route) => route.fulfill({ json: { thread_id: threadId, agents: agents() } }),
	);
}

/** A thread's overview with nothing in it (#364); `over` fills in what a test needs. */
export function overviewOf(threadId: string, over: Partial<ThreadOverview> = {}): ThreadOverview {
	return {
		thread_id: threadId,
		state: "open",
		overview: {
			version: 0,
			status: "idle",
			agent_status: "idle",
			goal: "",
			decisions: [],
			open_points: [],
			steps: [],
		},
		topics: {
			items: [],
			counts: { total: 0, done: 0, in_progress: 0, not_started: 0, stuck: 0, waiting: 0 },
		},
		agents: [],
		waiting_on: [],
		references: [],
		participants: [],
		activity: { items: [], more: false },
		...over,
	};
}

/**
 * Answers `GET /v1/threads/{id}/overview` (get_thread_overview) with what `overview()` says now (`"failed"` is a 500);
 * `requests` records the `activity_limit` of each read, so a test can tell how often the panel read.
 */
export async function mockThreadOverview(
	page: Page,
	threadId: string,
	overview: (limit: number) => ThreadOverview | "failed" = () => overviewOf(threadId),
) {
	const requests: number[] = [];
	await page.route(
		(url) => url.pathname === `/v1/threads/${threadId}/overview`,
		(route) => {
			const limit = Number(new URL(route.request().url()).searchParams.get("activity_limit") ?? 20);
			requests.push(limit);
			const body = overview(limit);
			if (body === "failed") {
				return route.fulfill({
					status: 500,
					contentType: "application/problem+json",
					body: JSON.stringify({
						type: "about:blank",
						title: "boom",
						status: 500,
						code: "internal",
					}),
				});
			}
			return route.fulfill({ json: body });
		},
	);
	return requests;
}

/** The `thread.agent_activity_changed` event: what an agent is doing in a thread now (#279). */
export function activityChanged(
	seq: number,
	threadId: string,
	agent: Actor,
	state: string,
	since: string,
	extra: {
		runner_offline?: boolean;
		ask_id?: string;
		queued_count?: number;
		queued_message_ids?: string[];
	} = {},
): HubEvent {
	return hubEvent(seq, "thread.agent_activity_changed", `thread:${threadId}`, {
		thread_id: threadId,
		agent_id: agent.id,
		agent_handle: agent.handle,
		agent_name: agent.display_name,
		...(agent.on_behalf_of ? { owner_name: agent.on_behalf_of.display_name } : {}),
		state,
		since,
		...extra,
	});
}

type SearchHit = components["schemas"]["SearchHit"];

/**
 * Answers `GET /v1/search` (search) with what `hits` says for the query, `{ problem }` as a failure; records the queries
 * asked (`q`, and `after` of a further page).
 */
export async function mockSearch(
	page: Page,
	hits: (
		query: string,
		after: string | null,
	) => { data: readonly SearchHit[]; nextCursor?: string } | { problem: Problem },
) {
	const asked: string[] = [];
	await page.route(
		(url) => url.pathname === "/v1/search",
		(route) => {
			const url = new URL(route.request().url());
			const query = url.searchParams.get("q") ?? "";
			asked.push(query);
			const answer = hits(query, url.searchParams.get("after"));
			if ("problem" in answer) {
				return route.fulfill({
					status: answer.problem.status,
					contentType: "application/problem+json",
					json: answer.problem,
				});
			}
			return route.fulfill({ json: { data: answer.data, next_cursor: answer.nextCursor ?? null } });
		},
	);
	return asked;
}

type Usage = components["schemas"]["Usage"];
type UsageTotals = components["schemas"]["UsageTotals"];

/** A figure of `get_usage`: three turns that all reported a cost, unless `over` says otherwise. */
export function usageTotals(over: Partial<UsageTotals> = {}): UsageTotals {
	return {
		turns: 3,
		input_tokens: 162_000,
		output_tokens: 12_800,
		cache_read_tokens: 240_000,
		cache_write_tokens: 18_000,
		cost_usd: 0.84,
		turns_without_cost: 0,
		...over,
	};
}

/** Nothing reported yet: what `get_usage` answers for an agent that ran no turn. */
export const noUsage: Usage = {
	agent: annasAgent,
	since: "2026-11-28T00:00:00Z",
	until: "2026-12-05T10:40:00Z",
	total: usageTotals({
		turns: 0,
		input_tokens: 0,
		output_tokens: 0,
		cache_read_tokens: 0,
		cache_write_tokens: 0,
		cost_usd: 0,
	}),
	by_day: [],
	by_session: [],
	by_swarm: [],
};

/**
 * Answers `GET /v1/usage` (get_usage) with what `usage` says now (or a failure), so a test can change it between
 * reads. Counts the reads. Later mocks win.
 */
export async function mockUsage(page: Page, usage: () => Usage | "failed" = () => noUsage) {
	const reads = { count: 0 };
	await page.route(
		(url) => url.pathname === "/v1/usage",
		(route) => {
			reads.count += 1;
			const answer = usage();
			return answer === "failed"
				? route.fulfill({
						status: 500,
						contentType: "application/problem+json",
						json: { type: "about:blank", title: "boom", status: 500, code: "internal" },
					})
				: route.fulfill({ json: answer });
		},
	);
	return reads;
}

export type AuditEvent = components["schemas"]["Event"];

/** An audited event, as `list_audit_log` returns it. */
export function auditEvent(
	n: number,
	type: string,
	payload: Record<string, unknown> = {},
	actor: Actor = anna,
): AuditEvent {
	return {
		seq: 400 + n,
		id: `evt_audit${n}`,
		type,
		occurred_at: `2026-12-01T10:${String(n).padStart(2, "0")}:00Z`,
		actor,
		via: { credential: "person" },
		subject: `user:usr_bob`,
		payload,
	};
}

/**
 * Answers `GET /v1/admin/audit`: `pages` is the log newest first; it filters by `type` and pages by `limit` (default 2
 * here, so paging is easy to see) with the entry's id as cursor. Resolves to the requests it saw.
 */
export async function mockAuditLog(
	page: Page,
	log: readonly AuditEvent[],
	options: { pageSize?: number; status?: number } = {},
) {
	const requests: URL[] = [];
	const size = options.pageSize ?? 2;
	await page.route(
		(url) => url.pathname === "/v1/admin/audit",
		(route) => {
			const url = new URL(route.request().url());
			requests.push(url);
			if (options.status) {
				return route.fulfill({
					status: options.status,
					contentType: "application/problem+json",
					json: {
						type: "about:blank",
						title: "no",
						status: options.status,
						code: "admin_required",
					},
				});
			}
			const type = url.searchParams.get("type");
			const after = url.searchParams.get("after");
			const matching = log.filter((event) => !type || event.type === type);
			const start = after ? matching.findIndex((event) => event.id === after) + 1 : 0;
			const data = matching.slice(start, start + size);
			const last = data.at(-1);
			const more = start + size < matching.length;
			return route.fulfill({ json: { data, next_cursor: more && last ? last.id : null } });
		},
	);
	return requests;
}

/**
 * Answers `POST /v1/me/profile` (set_me) with what `respond` says for the body and the `If-Match` it came with (a
 * problem to refuse it), and records both.
 */
export async function mockSetMe(
	page: Page,
	respond: (body: { display_name: string }, ifMatch: string) => { problem: Problem } | "ok" = () =>
		"ok",
) {
	const sent: { display_name: string; ifMatch: string }[] = [];
	await page.route("**/v1/me/profile", (route) => {
		const body = route.request().postDataJSON() as { display_name: string };
		const ifMatch = route.request().headers()["if-match"] ?? "";
		sent.push({ display_name: body.display_name, ifMatch });
		const result = respond(body, ifMatch);
		if (result !== "ok") {
			return route.fulfill({
				status: result.problem.status,
				contentType: "application/problem+json",
				body: JSON.stringify(result.problem),
			});
		}
		return route.fulfill({
			json: { user: bootstrapExample.me.user, agent: bootstrapExample.me.agent, seq: 1 },
		});
	});
	return sent;
}

/** Answers `GET /v1/me` (get_me) with what `me` says now, and counts the reads. */
export async function mockGetMe(page: Page, me: () => HubBootstrap["me"]) {
	const reads = { count: 0 };
	await page.route(
		(url) => url.pathname === "/v1/me",
		(route) => {
			reads.count++;
			return route.fulfill({ json: me() });
		},
	);
	return reads;
}

/**
 * The quiet reads the app makes in the background on most pages, answered empty: the event stream (empty), runners, search (no hits), thread sessions, wake
 * grants, usage, push status, an ask read by id (not found), swarm settings, and any thread's activity and overview. `e2e/fixtures.ts` registers it before every
 * test, so a spec that doesn't care about them needn't mock them, and one that does mocks them itself (later mocks win).
 * Anything else under `/v1` that no mock handles fails the test.
 */
export async function mockQuietReads(page: Page) {
	await mockEventStream(page);
	// The login page, the sidebar and Settings say the Org's name (ADR-0035): not named, unless a spec mocks it (`mockOrgAdmin`).
	await page.route(
		(url) => url.pathname === "/v1/org",
		(route) => route.fulfill({ json: { name: "" } }),
	);
	// The command centre and the composer read your extensions' commands (#668): none, unless a spec mocks them.
	await mockCommands(page, []);
	await mockRunners(page, []);
	// Settings → My agent lists the org's repos and, per runner, where it works in them (#618): none, unless a spec mocks them.
	await page.route(
		(url) => url.pathname === "/v1/repos",
		(route) => route.fulfill({ json: { data: [], next_cursor: null } }),
	);
	await page.route(
		(url) => /^\/v1\/runners\/[^/]+\/repo-placements$/.test(url.pathname),
		(route) => route.fulfill({ json: { data: [], next_cursor: null } }),
	);
	// Your scheduled messages (#309) are read by the sidebar and by every composer: none, unless a spec mocks them
	// (`mockScheduledHub` in e2e/scheduled-mocks.ts).
	await page.route(
		(url) => url.pathname === "/v1/scheduled-messages",
		(route) => route.fulfill({ json: { data: [], next_cursor: null } }),
	);
	await mockThreadSessions(page, []);
	await mockWakeGrants(page);
	await mockUsage(page);
	// The shell reads the agents once for the mention names (#626); a spec that cares adds `mockListAgents` later.
	await mockListAgents(page, []);
	await page.route(
		(url) => url.pathname === "/v1/me/push",
		(route) => route.fulfill({ json: { enabled: false, public_key: "" } }),
	);
	// The palette's quiet `is:open` read of the recents (#451, #512) fires whenever it opens, in a spec that mocks the
	// channel's threads and not the search. A spec that asserts on searches adds `mockSearch` later.
	await page.route(
		(url) => url.pathname === "/v1/search",
		(route) => route.fulfill({ json: { data: [], next_cursor: null } }),
	);
	await page.route("**/v1/me/agent/swarm-settings", (route) =>
		route.fulfill({
			json: { model: "", sub_agent_model: "", max_sub_agents: 4, hub_max_sub_agents: 4 },
		}),
	);
	// Opening a thread marks it read, fire-and-forget; specs that assert on it add `mockMarkThreadRead` later.
	await page.route(
		(url) => /^\/v1\/threads\/[^/]+\/read$/.test(url.pathname),
		(route) => route.fulfill({ json: { completed: 0, seq: 1 } }),
	);
	// An approval card reads its ask by id when the inbox doesn't have it (#621); quietly "not readable" unless a spec
	// mocks it (`mockGetAsk`).
	await page.route(
		(url) => /^\/v1\/asks\/[^/]+$/.test(url.pathname),
		(route) =>
			route.fulfill({
				status: 404,
				contentType: "application/problem+json",
				json: {
					type: "about:blank",
					title: "Not found",
					status: 404,
					code: "not_found",
					detail: "No such ask.",
					hint: "Check the id.",
				},
			}),
	);
	await page.route(
		(url) => /^\/v1\/threads\/[^/]+\/activity$/.test(url.pathname),
		(route) => {
			const threadId = new URL(route.request().url()).pathname.split("/")[3] ?? "";
			return route.fulfill({ json: { thread_id: threadId, agents: [] } });
		},
	);
	await page.route(
		(url) => /^\/v1\/threads\/[^/]+\/overview$/.test(url.pathname),
		(route) => {
			const threadId = new URL(route.request().url()).pathname.split("/")[3] ?? "";
			return route.fulfill({ json: overviewOf(threadId) });
		},
	);
}

type Command = components["schemas"]["Command"];
type CommandInvocation = components["schemas"]["CommandInvocation"];
type RunCommandRequest = components["schemas"]["RunCommandRequest"];

/** Answers `GET /v1/me/commands` (list_commands) with the given commands: the hub's own and the person's linked ones. */
export async function mockCommands(page: Page, commands: readonly Command[]) {
	await page.route(
		(url) => url.pathname === "/v1/me/commands",
		(route) => route.fulfill({ json: { data: commands, next_cursor: null } }),
	);
}

/**
 * Answers `POST /v1/me/extensions/{extension}/commands/{command}/invocations` (run_command) with a queued invocation, or
 * the problem `respond` returns; records what was asked (the path's ids and the body).
 */
export async function mockRunCommand(
	page: Page,
	respond: (asked: {
		extension: string;
		command: string;
		body: RunCommandRequest;
	}) => { problem: Problem } | undefined = () => undefined,
) {
	const asked: { extension: string; command: string; body: RunCommandRequest }[] = [];
	await page.route(
		(url) => /^\/v1\/me\/extensions\/[^/]+\/commands\/[^/]+\/invocations$/.test(url.pathname),
		(route) => {
			const [, , , , extension = "", , command = ""] = new URL(
				route.request().url(),
			).pathname.split("/");
			const request = {
				extension,
				command,
				body: route.request().postDataJSON() as RunCommandRequest,
			};
			asked.push(request);
			const refused = respond(request);
			if (refused) {
				return route.fulfill({
					status: refused.problem.status,
					contentType: "application/problem+json",
					json: refused.problem,
				});
			}
			const invocation: CommandInvocation = {
				id: "cmi_1",
				extension_id: extension,
				command_id: command,
				source: extension === "hub" ? "hub" : "linked",
				kind: "prompt",
				effects: "read",
				// With `space` the hub started the thread (#769): its root's id.
				thread_id: request.body.thread ?? (request.body.space ? "msg_started" : null),
				agent: annasAgent,
				invoker: anna,
				args: request.body.args ?? {},
				state: "queued",
				created_at: "2026-12-10T09:05:00Z",
			};
			return route.fulfill({ status: 201, json: invocation });
		},
	);
	return asked;
}

/**
 * Answers `POST /v1/ask-agent-about` (ask_agent_about, #444) with the reply the hub would post: the text of the request, in
 * the subject's thread, carrying the anchor of a diff subject. `respond` can refuse instead. Returns the requests, so a
 * test can read what was sent (an absent `to` is your own agent, `null` a plain comment).
 */
export async function mockAskAgentAbout(
	page: Page,
	respond: (body: Record<string, unknown>) => { status: number; problem?: Problem } | null = () =>
		null,
) {
	const requests: Request[] = [];
	await page.route(
		(url) => url.pathname === "/v1/ask-agent-about",
		(route) => {
			const request = route.request();
			requests.push(request);
			const body = request.postDataJSON() as Record<string, unknown>;
			const refused = respond(body);
			if (refused?.problem) {
				return route.fulfill({
					status: refused.status,
					contentType: "application/problem+json",
					json: refused.problem,
				});
			}
			const subject = body.subject as { kind: string; message_id?: string };
			return route.fulfill({
				status: 201,
				json: {
					...message(
						`msg_asked_${requests.length}`,
						(body.thread_id as string | undefined) ?? "msg_root",
						anna,
						(body.body as string | undefined) ?? "Please explain this.",
						"2026-12-18T10:50:00Z",
					),
					...(subject.kind === "diff" ? { anchor: subject } : {}),
				},
			});
		},
	);
	return requests;
}

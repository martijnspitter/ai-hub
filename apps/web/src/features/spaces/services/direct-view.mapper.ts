import type {
	CommandViewData,
	CommandViewItem,
	CommandViewOption,
} from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import type { Actor, Message } from "@/features/channels";
import type { Person } from "@/features/composer";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import { paths } from "@/shared/lib/paths";

/** The accessory options of the direct view: everyone, or people only, or agents only. */
export const directWhereAll = "all";
export const directWherePeople = "people";
export const directWhereAgents = "agents";

function toDirectOptions(): CommandViewOption[] {
	return [
		{ id: directWhereAll, label: translate("chat.direct.where.all") },
		{ id: directWherePeople, label: translate("chat.direct.where.people") },
		{ id: directWhereAgents, label: translate("chat.direct.where.agents") },
	];
}

export interface DirectViewInput {
	readonly people: readonly Person[];
	readonly me: ChatMe | null;
	readonly conversations: readonly DirectConversation[];
	readonly actors: Readonly<Record<string, Actor>>;
	/** The conversation with your own agent, which starts with its first message. */
	readonly selfId: string | null;
	readonly where: string;
	readonly state: "loading" | "ready" | "failed";
}

/** The conversation you have with exactly this handle (you and them, nobody else), or null. */
export function existingConversationId(
	handle: string,
	conversations: readonly DirectConversation[],
	actors: Readonly<Record<string, Actor>>,
	me: ChatMe | null,
): string | null {
	const wanted = handle.toLowerCase();
	const found = conversations.find((conversation) => {
		const others = conversation.participantIds
			.filter((id) => id !== me?.user.id)
			.map((id) => actors[id]?.handle.toLowerCase());
		return others.length === 1 && others[0] === wanted;
	});
	return found?.id ?? null;
}

/**
 * Everyone you can talk to: each person (except you, a conversation with yourself is your agent's) and each agent (your
 * own included), as the items of the `chat.direct` view. The command centre filters them by what is typed; `where`
 * narrows them to people or to agents. `↵` starts the conversation with the handle (or continues the one you have) and
 * opens it; your own agent's is the page of "My agent". `⌘K` offers the agent's profile when its id is known.
 */
export function toDirectViewData(input: DirectViewInput): CommandViewData {
	const { people, me, conversations, actors, selfId, where, state } = input;
	const options = toDirectOptions();
	if (state !== "ready" && people.length === 0) {
		return { state, items: [], options };
	}
	const items: CommandViewItem[] = [];
	for (const person of people) {
		const agentHandle = `${person.handle}/agent`;
		const agentId = Object.values(actors).find(
			(actor) => actor.type === "agent" && actor.handle.toLowerCase() === agentHandle.toLowerCase(),
		)?.id;
		const profile = agentId
			? [
					{
						actionId: "nav.open",
						data: { path: paths.agentProfile(agentId) },
						label: "actions.conversation.openProfile" as const,
					},
				]
			: [];
		const entries = [
			...(person.id === me?.user.id
				? []
				: [
						{
							handle: person.handle,
							kind: "person" as const,
							label: person.displayName,
							hint: translate("actor.handle", { handle: person.handle }),
						},
					]),
			{
				handle: agentHandle,
				kind: "agent" as const,
				label: translate("chat.agentOf", { name: person.displayName }),
				hint: `${translate("actor.handle", { handle: agentHandle })} · ${translate("chat.direct.agentOf", { name: person.displayName })}`,
			},
		];
		for (const entry of entries) {
			if (
				(where === directWherePeople && entry.kind !== "person") ||
				(where === directWhereAgents && entry.kind !== "agent")
			) {
				continue;
			}
			const mine = entry.handle === me?.agent.handle;
			const conversationId = mine
				? selfId
				: existingConversationId(entry.handle, conversations, actors, me);
			items.push({
				id: entry.handle,
				label: entry.label,
				hint: entry.hint,
				actions: {
					primary: mine
						? {
								actionId: "nav.open",
								data: { path: paths.me },
								label: "actions.conversation.start",
							}
						: {
								actionId: "conversation.start",
								data: { handles: entry.handle, open: "true" },
								label: "actions.conversation.start",
							},
					...(profile.length > 0 ? { more: profile } : {}),
				},
				detail: { handle: entry.handle, conversationId: conversationId ?? "" },
			});
		}
	}
	return { state: "ready", items, options };
}

export interface DirectDetailMessage {
	readonly id: string;
	readonly author: string;
	readonly text: string;
}

/** How many of the latest messages the detail pane shows. */
const directDetailCount = 3;

/** The latest messages of a conversation as the detail pane shows them, oldest first: thread starters, latest threads. */
export function toDirectDetailMessages(
	roots: readonly Pick<Message, "id" | "author" | "body" | "deleted" | "createdAt">[],
): DirectDetailMessage[] {
	return roots
		.filter((message) => !message.deleted)
		.slice(-directDetailCount)
		.map((message) => ({
			id: message.id,
			author: message.author.display_name,
			text: message.body,
		}));
}

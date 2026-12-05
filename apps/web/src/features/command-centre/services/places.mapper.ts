import { translate } from "@/core/i18n/translate";
import type { Actor, Channel, ThreadSummary } from "@/features/channels";
import {
	type ChatMe,
	conversationLabel,
	type DirectConversation,
	toThreadTitle,
} from "@/features/chat";
import type { Place } from "../types/command-centre.types";

export interface PlacesInput {
	readonly channels: readonly Channel[];
	readonly conversations: readonly DirectConversation[];
	readonly self: DirectConversation | null;
	readonly actors: Readonly<Record<string, Actor>>;
	readonly me: ChatMe | null;
	/** Latest activity first. */
	readonly threads: readonly ThreadSummary[];
}

/** How many of the latest threads are places: the command centre finds the rest through their channels. */
export const maxThreadPlaces = 30;

const enc = encodeURIComponent;

const place = (kind: Place["kind"], label: string, hint: string, path: string): Place => ({
	id: `place:${path}`,
	kind,
	label,
	hint,
	path,
});

/** Where the person can go: channels, direct conversations, recent threads, people they talk with and agents. */
export function toPlaces({
	channels,
	conversations,
	self,
	actors,
	me,
	threads,
}: PlacesInput): Place[] {
	const places: Place[] = [];
	const spaces = new Map<string, { label: string; base: string }>();

	for (const channel of channels) {
		const label = translate("channels.name", { name: channel.name });
		const base = `/channels/${enc(channel.name)}`;
		spaces.set(channel.id, { label, base });
		places.push(place("channel", label, channel.topic, base));
	}

	for (const conversation of conversations) {
		const isSelf = conversation.id === self?.id;
		const label = isSelf ? translate("nav.me") : conversationLabel(conversation, actors, me);
		const base = isSelf ? "/me" : `/direct/${enc(conversation.id)}`;
		spaces.set(conversation.id, { label, base });
		places.push(place("conversation", label, translate("commandCentre.kind.conversation"), base));
	}

	// Archived threads are put away (#287): they stay reachable by link and search, not as places.
	for (const summary of threads
		.filter((thread) => thread.state !== "archived")
		.slice(0, maxThreadPlaces)) {
		const space = spaces.get(summary.channelId);
		const title = toThreadTitle(summary.root);
		if (space && title !== "") {
			places.push(place("thread", title, space.label, `${space.base}/threads/${enc(summary.id)}`));
		}
	}

	for (const actor of Object.values(actors)) {
		if (actor.type === "agent") {
			places.push(
				place(
					"agent",
					actor.display_name,
					translate("actor.handle", { handle: actor.handle }),
					`/agents/${enc(actor.id)}`,
				),
			);
		} else if (actor.type === "user" && actor.id !== me?.user.id) {
			const talk = conversations.find(
				(conversation) =>
					conversation.id !== self?.id &&
					conversation.participantIds.length === 2 &&
					conversation.participantIds.includes(actor.id),
			);
			if (talk) {
				places.push(
					place(
						"person",
						actor.display_name,
						translate("actor.handle", { handle: actor.handle }),
						`/direct/${enc(talk.id)}`,
					),
				);
			}
		}
	}
	// A conversation with one person is both a conversation and that person: one place per path.
	return [...new Map(places.map((p) => [p.id, p])).values()];
}

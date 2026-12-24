import { translate } from "@/core/i18n/translate";
import type { Actor, Channel } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import { conversationLabel } from "@/features/direct-conversations";
import type { Place } from "../types/command-centre.types";

export interface PlacesInput {
	readonly channels: readonly Channel[];
	readonly conversations: readonly DirectConversation[];
	readonly self: DirectConversation | null;
	readonly actors: Readonly<Record<string, Actor>>;
	readonly me: ChatMe | null;
}

const enc = encodeURIComponent;

const place = (kind: Place["kind"], label: string, hint: string, path: string): Place => ({
	id: `place:${path}`,
	kind,
	label,
	hint,
	path,
});

/** x */
export function toPlaces({ channels, conversations, self, actors, me }: PlacesInput): Place[] {
	const places: Place[] = [];

	for (const channel of channels) {
		const label = translate("channels.name", { name: channel.name });
		const base = `/channels/${enc(channel.name)}`;
		places.push(place("channel", label, channel.topic, base));
	}

	for (const conversation of conversations) {
		const isSelf = conversation.id === self?.id;
		const label = isSelf ? translate("nav.me") : conversationLabel(conversation, actors, me);
		const base = isSelf ? "/me" : `/direct/${enc(conversation.id)}`;
		places.push(place("conversation", label, translate("commandCentre.kind.conversation"), base));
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

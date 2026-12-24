import { translate } from "@/core/i18n/translate";
import { type Message, type Reaction, reactionEmojis } from "@/features/channels";
import type { ReactionChipViewModel, ReactionChoiceViewModel } from "../types/message.types";

/** Names shown before this many "+N more". */
const namesShown = 5;

/** The emoji on a message, in the order each was first used; `mine` is whether `meId` is among who reacted. */
export function toReactionChips(
	reactions: readonly Reaction[] | undefined,
	meId: string | null,
): ReactionChipViewModel[] {
	return (reactions ?? []).map((reaction) => {
		const names = reaction.actors.map((actor) =>
			actor.id === meId ? translate("reaction.you") : actor.display_name,
		);
		const shown = names.slice(0, namesShown);
		if (names.length > shown.length) {
			shown.push(translate("reaction.more", { count: names.length - shown.length }));
		}
		const who = shown.join(", ");
		return {
			emoji: reaction.emoji,
			count: reaction.actors.length,
			mine: reaction.actors.some((actor) => actor.id === meId),
			label: translate("reaction.chip", { emoji: reaction.emoji, count: names.length, who }),
			who: translate("reaction.who", { who, emoji: reaction.emoji }),
		};
	});
}

/** The reactions there are, in the order the picker offers them; none for a deleted message. */
export function toReactionChoices(
	message: Pick<Message, "reactions" | "deleted">,
	meId: string | null,
): ReactionChoiceViewModel[] {
	if (message.deleted) {
		return [];
	}
	return reactionEmojis.map((emoji) => ({
		emoji,
		mine:
			meId !== null &&
			(message.reactions
				?.find((reaction) => reaction.emoji === emoji)
				?.actors.some((actor) => actor.id === meId) ??
				false),
		label: translate("reaction.choice", { emoji, name: translate(`reaction.name.${emoji}`) }),
	}));
}

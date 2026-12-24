import { useChannelsRepository } from "@/features/channels";
import { useChatMeRepository, useConversationsRepository } from "@/features/direct-conversations";
import type { PlacesInput } from "../services/places.mapper";

/** What the places are made of: the channels, conversations and actors the app knows. */
export function usePlacesRepository(): PlacesInput {
	const { conversations, self, actors } = useConversationsRepository();
	return {
		channels: useChannelsRepository(),
		conversations,
		self,
		actors,
		me: useChatMeRepository(),
	};
}

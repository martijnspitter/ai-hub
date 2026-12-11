import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useChannelsRepository } from "@/features/channels";
import { useStarredRepository } from "../repositories/use-starred.repository";
import { useStarsReadyRepository } from "../repositories/use-stars-ready.repository";
import { StarsServiceToken } from "../services/stars.service";

/**
 * The one-time move (#663): once the stars of the channels and of the direct conversations are known, the stars this
 * browser kept locally go to the hub, and its preferences keep none. Mounted by the sidebar, which knows the conversations.
 */
export function useMoveLocalStars(conversationIds: readonly string[]) {
	const service = useInjected(StarsServiceToken);
	const channels = useChannelsRepository();
	const starred = useStarredRepository();
	const ready = useStarsReadyRepository();
	// biome-ignore lint/correctness/useExhaustiveDependencies: runs once the stars are known; taking the local stars empties them, so later runs do nothing
	useEffect(() => {
		if (ready) {
			void service.loadLocalStars({
				channels: channels.filter((channel) => channel.isMember),
				conversationIds,
				starred,
			});
		}
	}, [service, ready]);
}

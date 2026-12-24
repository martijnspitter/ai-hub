import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import type { SendTarget } from "@/features/composer";
import {
	conversationLabel,
	participantHandles,
	useChatMeRepository,
	useConversationRepository,
	useConversationsRepository,
} from "@/features/direct-conversations";
import { useChatChannelRepository } from "../repositories/use-chat-channels.repository";
import {
	useArchivedThreadsRepository,
	useOlderThreadsCursorRepository,
	useSpaceThreadsRepository,
} from "../repositories/use-space-threads.repository";
import { type OlderThreadsSpace, SpacesServiceToken } from "../services/spaces.service";
import type { ChatSpace, SpaceLink } from "../types/space.types";

/**
 * What a page of a channel or direct conversation knows about its space, with a thread open or not: what it is called,
 * where it is, where a message to it goes and its threads (the archived ones with `archived`), loaded on open into the
 * view scope `scope` and paged back on request. The page ends the scope.
 */
export function useSpace(space: ChatSpace, scope: string, archived = false) {
	const service = useInjected(SpacesServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const me = useChatMeRepository();
	const { self, actors, loaded: conversationsLoaded } = useConversationsRepository();
	const channelName = space.kind === "channel" ? space.channel : null;
	const conversationId = space.kind === "direct" ? space.conversationId : null;
	const channel = useChatChannelRepository(channelName);
	const conversation = useConversationRepository(conversationId);
	const selfId = self?.id ?? null;
	const spaceId = channelName !== null ? (channel?.id ?? null) : (conversationId ?? selfId);

	const showArchived = archived && channelName !== null;
	const liveThreads = useSpaceThreadsRepository(spaceId);
	const archivedThreads = useArchivedThreadsRepository(spaceId);
	const threads = showArchived ? archivedThreads : liveThreads;
	const olderCursor = useOlderThreadsCursorRepository(spaceId);
	// Each page of older threads is its own request, by the cursor it starts after.
	const loadingOlder =
		useRequestStatusRepository(scope, `older:${String(olderCursor)}`) === "pending";
	const spaceLoad = useLoadStatusRepository(scope, "space");

	useEffect(() => {
		void scopes.track(scope, "space", () =>
			service.loadSpace(channelName, conversationId ?? selfId, showArchived),
		);
	}, [scopes, scope, service, channelName, conversationId, selfId, showArchived]);
	const loadSpace = () =>
		void scopes.track(scope, "space", () =>
			service.loadSpace(channelName, conversationId ?? selfId),
		);

	const target: SendTarget | null =
		space.kind === "channel"
			? channel
				? { kind: "channel", channelId: channel.id }
				: null
			: space.kind === "direct"
				? { kind: "direct", conversationId: space.conversationId }
				: me
					? { kind: "self", conversationId: selfId, partnerHandle: me.agent.handle }
					: null;
	const link: SpaceLink =
		space.kind === "channel"
			? { kind: "channel", channel: space.channel }
			: space.kind === "direct"
				? { kind: "direct", conversationId: space.conversationId }
				: { kind: "self" };

	let title = "";
	let subtitle = "";
	switch (space.kind) {
		case "channel":
			title = translate("channels.name", { name: space.channel });
			subtitle = channel?.topic ?? "";
			break;
		case "direct":
			title = conversation
				? conversationLabel(conversation, actors, me)
				: translate("chat.loading");
			subtitle = conversation ? participantHandles(conversation, actors) : "";
			break;
		case "self":
			title = translate("nav.me");
			subtitle = translate("chat.self.description");
	}

	const olderSpace: OlderThreadsSpace | null =
		spaceId === null
			? null
			: space.kind === "channel"
				? { kind: "channel", channelId: spaceId }
				: { kind: "direct", conversationId: spaceId };
	const loadOlder = () => {
		if (!olderSpace || typeof olderCursor !== "string" || loadingOlder) {
			return;
		}
		// On success the cursor moves on; on failure a notice says why and the button offers it again.
		void scopes.track(scope, `older:${olderCursor}`, () =>
			olderSpace.kind === "channel"
				? actions.request(
						"channel.loadOlderThreads",
						contextOf({ channelId: olderSpace.channelId, after: olderCursor }),
					)
				: actions.request(
						"conversation.loadOlderThreads",
						contextOf({ conversationId: olderSpace.conversationId, after: olderCursor }),
					),
		);
	};

	// The first message to your own agent starts that conversation, and the chat then has it in its list before the
	// composer posts into it (the composer asks, through `startConversation`).
	const startConversation = async (partnerHandle: string): Promise<string | null> => {
		const started = await actions.runById(
			"conversation.start",
			contextOf({ handles: partnerHandle }),
		);
		if (!started?.ok) {
			return null;
		}
		await service.loadConversations();
		return started.value as string;
	};

	const status =
		space.kind === "self" && !conversationsLoaded
			? "loading"
			: space.kind === "self" && selfId === null
				? "ready"
				: spaceLoad;

	return {
		viewModel: {
			me,
			actors,
			channel,
			conversation,
			spaceId,
			link,
			target,
			title,
			subtitle,
			status,
			threads,
			archived: showArchived,
			older:
				showArchived || typeof olderCursor !== "string"
					? ("none" as const)
					: loadingOlder
						? ("loading" as const)
						: ("more" as const),
		},
		handlers: {
			onRetryLoad: loadSpace,
			onLoadOlder: loadOlder,
			onStartConversation: startConversation,
		},
	};
}

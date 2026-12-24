import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { approvalAskIds } from "@/features/cards";
import type { Actor } from "@/features/channels";
import { useApprovalCards, usePendingSends } from "@/features/messages";
import { toNotifyViewModel } from "@/features/notifications";
import { type ChatSpace, spacePath, useSpace } from "@/features/spaces";
import { compareTimestamps } from "@/shared/lib/timestamps";
import { toTimelineItemViewModel } from "../services/timeline.mapper";

/**
 * A channel or direct conversation with no thread open: its top-level messages oldest first (each starts a thread) and
 * messages on their way, under a header. Loaded on open, then live from the event stream. `archived` is the channel's
 * "Archived" filter (#287): its archived threads instead of the live ones.
 */
export function useTimeline(space: ChatSpace, archived = false) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { viewModel: page, handlers: spaceHandlers } = useSpace(space, scope, archived);
	const { me, actors, channel, conversation, threads } = page;
	const cards = useApprovalCards(
		scope,
		threads.flatMap((t) => approvalAskIds(t.root.cards)),
	);
	const sends = usePendingSends(page.spaceId, null, page.target, cards.viewModel.meId);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	// The agents you talk to here, whose presence the header shows: yours with yourself, the others' agents in a
	// direct conversation (#16).
	const agents =
		space.kind === "self"
			? me
				? [{ id: me.agent.id, name: me.agent.display_name }]
				: []
			: space.kind === "direct" && conversation
				? conversation.participantIds
						.map((id) => actors[id])
						.filter((actor): actor is Actor => actor?.type === "agent" && actor.id !== me?.agent.id)
						.map((actor) => ({ id: actor.id, name: actor.display_name }))
				: [];

	const timeline = [...threads]
		.sort(
			(a, b) => compareTimestamps(a.root.createdAt, b.root.createdAt) || a.id.localeCompare(b.id),
		)
		.map((summary) =>
			toTimelineItemViewModel(summary, cards.viewModel, spacePath(page.link, summary.id)),
		);
	// The timeline is the list of threads: `j`/`k`/`enter` select and open one. (With a thread open the thread actions
	// move through the thread list.)
	const list = useListSelection(
		scope,
		timeline.map((item) => ({
			id: item.id,
			openPath: item.path,
			// The selected thread closes or archives with `x` and `shift+E` (#584).
			itemContexts: ["thread-row"],
			itemData: {
				threadId: item.id,
				threadState: threads.find((t) => t.id === item.id)?.state ?? "open",
			},
		})),
	);

	const channelNotify = channel?.notify ?? "normal";
	// The place for the command centre (#666).
	usePlace(
		space.kind === "channel" ? "channel" : space.kind === "direct" ? "direct" : null,
		channel
			? {
					channelId: channel.id,
					channelName: channel.name,
					channelNotify,
					channelRepo: channel.repo ?? "",
				}
			: {},
	);
	const toggleChannelMute = () =>
		channel &&
		void actions.runById("channel.toggleMute", contextOf({ channelId: channel.id, channelNotify }));
	const chooseChannelRepo = () =>
		channel &&
		void actions.runById(
			"channel.chooseRepo",
			contextOf({ channelId: channel.id, channelRepo: channel.repo ?? "" }),
		);
	const toggleChannelFollow = () =>
		channel &&
		void actions.runById(
			"channel.toggleFollow",
			contextOf({ channelId: channel.id, channelNotify }),
		);

	return {
		viewModel: {
			title: page.title,
			subtitle: page.subtitle,
			agents,
			link: page.link,
			target: page.target,
			spaceId: page.spaceId,
			status: page.status,
			timeline,
			selectedId: list.selectedId,
			isEmpty: timeline.length === 0,
			archived: page.archived,
			channelId: channel?.id ?? "",
			channelNotifyMode: channelNotify,
			channelRepo: channel?.repo ?? "",
			channelRepoRemoved: channel?.repoRemoved ?? false,
			// Any member may set it (`set_channel_repo`); the hub says who is one.
			canSetChannelRepo: channel?.isMember ?? false,
			agentsCount: translate("chat.agents.count", { count: String(agents.length) }),
			channelMenuLabel: channel
				? translate("channel.menu.label", {
						name: translate("channels.name", { name: channel.name }),
					})
				: "",
			channelNotify: channel
				? toNotifyViewModel(
						channel.notify,
						translate("channels.name", { name: channel.name }),
						null,
					)
				: null,
			older: page.older,
			pending: sends.viewModel.pending,
			composerLabel: translate("chat.composer.label", {
				name: space.kind === "self" ? (me?.agent.display_name ?? page.title) : page.title,
			}),
		},
		handlers: {
			...list.handlers,
			...cards.handlers,
			...sends.handlers,
			...spaceHandlers,
			onOpenPath: (path: string) => void actions.runById("nav.open", contextOf({ path })),
			onToggleChannelMute: toggleChannelMute,
			onToggleChannelFollow: toggleChannelFollow,
			onChooseChannelRepo: chooseChannelRepo,
		},
	};
}

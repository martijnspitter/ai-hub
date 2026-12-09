import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { toChannelRepoTag } from "../services/repo-tag.mapper";

/** The channel header's repo tag (#604): a click runs `channel.chooseRepo`, the same as "Repo…" in the menu and `⌘K`. */
export function useChannelRepoTag(
	channelId: string,
	repo: string,
	canSet: boolean,
	removed: boolean,
) {
	const actions = useInjected(ActionServiceToken);
	return {
		viewModel: toChannelRepoTag(repo, canSet, removed),
		handlers: {
			onChoose: () =>
				void actions.runById("channel.chooseRepo", contextOf({ channelId, channelRepo: repo })),
		},
	};
}

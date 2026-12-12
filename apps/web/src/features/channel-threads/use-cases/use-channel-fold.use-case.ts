import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";

/** The chevron on a channel row of the sidebar (#553): whether its threads show, what the chevron says, and the toggle. */
export function useChannelFold(channel: {
	readonly spaceId: string;
	readonly rowKey: string;
	readonly label: string;
}) {
	const actions = useInjected(ActionServiceToken);
	const unfolded = useUiPrefsRepository().unfolded.includes(channel.rowKey);
	return {
		viewModel: {
			unfolded,
			label: translate(unfolded ? "channelThreads.hide" : "channelThreads.show", {
				channel: channel.label,
			}),
		},
		// The keys and `⌘K` run the same actions.
		handlers: {
			onToggle: () =>
				void actions.runById(
					unfolded ? "channel.hideThreads" : "channel.showThreads",
					contextOf({ channelId: channel.spaceId, foldKey: channel.rowKey }),
				),
		},
	};
}

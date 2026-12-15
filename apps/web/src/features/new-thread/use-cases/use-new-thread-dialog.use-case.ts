import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useNewThreadChannelRepository,
	useNewThreadDraftRepository,
} from "../repositories/use-new-thread.repository";
import { NewThreadServiceToken } from "../services/new-thread.service";

/**
 * Whether the New thread form of a channel is open (#769), and where: a dialog, on a phone the usual sheet. While it is
 * open it tells the action system (`new-thread`, with the channel and the repo it would start in), which the repo picker
 * of the command centre reads.
 */
export function useNewThreadDialog(channel: string) {
	const service = useInjected(NewThreadServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { narrow } = useLayoutRepository();
	const draft = useNewThreadDraftRepository(channel);
	const channelRepo = useNewThreadChannelRepository(channel)?.repo ?? "";
	const open = draft.open;
	const currentRepo = draft.repo === "" ? channelRepo : draft.repo;

	useEffect(() => {
		if (open) {
			void actions.publish(scope, ["new-thread"], {
				newThreadChannel: channel,
				composerRepo: currentRepo,
			});
		} else {
			void scopes.end(scope);
		}
	}, [actions, scopes, scope, open, channel, currentRepo]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			open,
			sheet: narrow,
			title: translate("newThread.title"),
			description: translate("newThread.titleIn", {
				channel: translate("channels.name", { name: channel }),
			}),
			closeLabel: translate("newThread.close"),
		},
		handlers: {
			onOpenChange: (next: boolean) => {
				if (!next) {
					void service.changeDraft(channel, { open: false });
				}
			},
		},
	};
}

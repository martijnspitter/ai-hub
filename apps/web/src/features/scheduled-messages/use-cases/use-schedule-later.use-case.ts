import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { useScheduleDraftRepository } from "../repositories/use-schedule-draft.repository";
import { useScheduledAvailableRepository } from "../repositories/use-scheduled-available.repository";

export interface ScheduleLaterProps {
	/** The composer's view scope: the picker's draft is kept under it. */
	readonly scope: string;
	/** Where the message goes, as the picker names it (`#dev`). */
	readonly where: string;
	/** The composer has something to send and somewhere to send it. */
	readonly canSchedule: boolean;
}

/**
 * The "Send later" button of a composer (#309) and the key that does the same (`composer.sendLater`). While the composer
 * has something to send it tells the action system its picker's scope and where the message goes; the picker's own
 * dialog is `useSchedulePicker`.
 */
export function useScheduleLater({ scope, where, canSchedule }: ScheduleLaterProps) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const publishScope = useId();
	const available = useScheduledAvailableRepository();
	const open = useScheduleDraftRepository(scope).open;
	const ready = available && canSchedule && !open;

	useEffect(() => {
		void actions.publish(publishScope, [], {
			scheduleScope: scope,
			scheduleWhere: where,
			canSchedule: String(ready),
		});
	}, [actions, publishScope, scope, where, ready]);
	useEffect(() => () => void scopes.end(publishScope), [scopes, publishScope]);

	return {
		viewModel: {
			available,
			enabled: canSchedule,
			label: translate("scheduled.sendLater"),
			hint: translate("scheduled.sendLater.hint", {
				keys: formatBinding("mod+shift+enter", isMacPlatform()).join(" "),
			}),
		},
		handlers: {
			onOpen: () =>
				void actions.runById(
					"composer.sendLater",
					contextOf({ scheduleScope: scope, scheduleWhere: where, canSchedule: "true" }),
				),
		},
	};
}

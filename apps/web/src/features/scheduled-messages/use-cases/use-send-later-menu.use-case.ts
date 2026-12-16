import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import type { SplitButtonMenu } from "@/shared/ui/split-button";
import type { ScheduleLaterProps } from "./use-schedule-later.use-case";

/**
 * The menu of a composer's split Send button (#787): "Send later…" with the keys of `composer.sendLater`. Choosing it
 * runs that action, which opens the time picker (`ScheduleLaterView` draws the picker). The chevron is disabled exactly
 * when the action can't run; on a phone the menu is a sheet.
 */
export function useSendLaterMenu({
	scope,
	where,
	canSchedule,
}: ScheduleLaterProps): SplitButtonMenu {
	const actions = useInjected(ActionServiceToken);
	const { narrow } = useLayoutRepository();
	const label = translate("scheduled.sendOptions");
	return {
		label,
		disabled: !canSchedule,
		sheet: narrow
			? { title: label, closeLabel: translate("scheduled.sendOptions.close") }
			: undefined,
		items: [
			{
				id: "send-later",
				label: translate("actions.composer.sendLater"),
				keys: formatBinding("mod+shift+enter", isMacPlatform()),
				onSelect: () =>
					void actions.runById(
						"composer.sendLater",
						contextOf({ scheduleScope: scope, scheduleWhere: where, canSchedule: "true" }),
					),
			},
		],
	};
}

import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useScheduleDraftRepository } from "../repositories/use-schedule-draft.repository";

export interface ScheduleLaterProps {
	/** The composer's view scope: the picker's draft is kept under it. */
	readonly scope: string;
	/** Where the message goes, as the picker names it (`#dev`). */
	readonly where: string;
	/** The composer has something to send and somewhere to send it. */
	readonly canSchedule: boolean;
}

/**
 * The key of "Send later" in a composer (#309, `composer.sendLater`). While the composer has something to send it tells
 * the action system its picker's scope and where the message goes; the picker's own dialog is `useSchedulePicker`, and
 * the menu item that does the same as the key is `useSendLaterMenu` (#787).
 */
export function useScheduleLater({ scope, where, canSchedule }: ScheduleLaterProps) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const publishScope = useId();
	const open = useScheduleDraftRepository(scope).open;
	const ready = canSchedule && !open;

	useEffect(() => {
		void actions.publish(publishScope, [], {
			scheduleScope: scope,
			scheduleWhere: where,
			canSchedule: String(ready),
		});
	}, [actions, publishScope, scope, where, ready]);
	useEffect(() => () => void scopes.end(publishScope), [scopes, publishScope]);
}

import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { usePushRepository } from "../repositories/use-push.repository";
import { NotificationsServiceToken } from "../services/notifications.service";
import { toPushStatus } from "../services/push-status.mapper";

/**
 * The opt-in for Web Push in this browser (Settings → Notifications, #427): hidden until the hub says push is on, then
 * off, on, blocked or unsupported. Turning it on or off is an action; the button waits while it runs.
 */
export function usePush() {
	const service = useInjected(NotificationsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const push = usePushRepository();
	const toggling = useRequestStatusRepository(scope, "toggle") === "pending";

	useEffect(() => {
		if (push.userId) {
			void service.loadPush(push.userId);
		}
		return () => void scopes.end(scope);
	}, [service, scopes, scope, push.userId]);

	return {
		viewModel: { status: toPushStatus(push), busy: toggling },
		handlers: {
			onEnable: () =>
				void scopes.track(scope, "toggle", () =>
					actions.request(
						"push.enable",
						contextOf({ userId: push.userId ?? "", publicKey: push.publicKey }),
					),
				),
			onDisable: () =>
				void scopes.track(scope, "toggle", () => actions.request("push.disable", contextOf({}))),
		},
	};
}

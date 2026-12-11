import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useStarredRepository } from "../repositories/use-starred.repository";

/**
 * The star in a chat's header: starred spaces sit in the sidebar's Starred section (#655), on the hub (#663).
 * `label` is what the space is called ("#dev"); `kind` says whether it is a channel or a direct conversation.
 */
export function useSpaceStar(spaceId: string, label: string, kind: "channel" | "direct") {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const starred = useStarredRepository().includes(spaceId);

	// The open space is in the action context, so `⌘K` offers "Star or unstar this space" in a channel or conversation (#655).
	useEffect(() => {
		void actions.publish(scope, ["space"], { spaceId, spaceKind: kind, starred: String(starred) });
	}, [actions, scope, spaceId, kind, starred]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			starred,
			label: translate(starred ? "nav.unstar" : "nav.star", { name: label }),
		},
		handlers: {
			onToggle: () =>
				void actions.runById(
					"sidebar.toggleStar",
					contextOf({ spaceId, spaceKind: kind, starred: String(starred) }),
				),
		},
	};
}

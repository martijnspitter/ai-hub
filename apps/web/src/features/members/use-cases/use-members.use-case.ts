import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSessionRepository } from "@/features/session";
import {
	useMemberConfirmationRepository,
	useMembersRepository,
} from "../repositories/use-members.repository";
import { toConfirmationDialog, toMemberSections } from "../services/members.mapper";
import { MembersServiceToken } from "../services/members.service";

/**
 * Settings → Hub → Members (#649): everyone in the org, who is an admin and who is deactivated, and for admins the
 * menu of each row (Make admin / Make member, Deactivate…, Reactivate). The list follows `user.joined`,
 * `user.role_changed`, `user.deactivated` and `user.reactivated`, so a change made with the CLI shows without a reload.
 * The selected row publishes the context `member`, so its actions are in `⌘K` and the help while it is selected.
 */
export function useMembers() {
	const service = useInjected(MembersServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const meId = useSessionRepository().me?.user.id ?? null;
	const members = useMembersRepository();
	const confirmation = useMemberConfirmationRepository(scope);
	const load = useLoadStatusRepository(scope, "members");
	const narrow = useLayoutRepository().narrow;

	useEffect(() => {
		void scopes.track(scope, "members", () => service.loadMembers());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	const sections = toMemberSections(members ?? [], meId, scope);
	const rows = [...sections.active, ...sections.deactivated];
	const selection = useListSelection(
		scope,
		rows.map((row) => ({ id: row.id, itemContexts: ["member"], itemData: row.data })),
	);
	const dialog = toConfirmationDialog(confirmation);
	const dropConfirmation = () => void actions.runById("members.cancelAsk", contextOf({ scope }));

	return {
		viewModel: {
			status: members ? ("ready" as const) : load,
			active: sections.active,
			deactivated: sections.deactivated,
			alone: members !== null && sections.active.length === 1 && sections.deactivated.length === 0,
			selectedId: selection.selectedId,
			narrow,
			confirmationOpen: confirmation !== null,
			confirmationTitle: dialog.title,
			confirmationDescription: dialog.description,
			confirmationConfirm: dialog.confirm,
		},
		handlers: {
			...selection.handlers,
			onRetry: () => void scopes.track(scope, "members", () => service.loadMembers()),
			onMenuAction: (actionId: string, data: Readonly<Record<string, string>>) =>
				void actions.runById(actionId, contextOf(data)),
			onCancelConfirmation: dropConfirmation,
			onConfirm: () => {
				if (!confirmation) {
					return;
				}
				dropConfirmation();
				void actions.runById(
					confirmation.kind === "deactivate" ? "members.deactivate" : "members.makeMember",
					contextOf({ userId: confirmation.id, confirmed: "true" }),
				);
			},
		},
	};
}

import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useHubCatalog } from "@/features/extensions";
import { useSessionRepository } from "@/features/session";
import {
	useHubCommandPeopleRepository,
	useHubExtensionsRepository,
	useHubExtensionsStaleRepository,
	useWithdrawalRepository,
} from "../repositories/use-hub-commands.repository";
import {
	toAdminExtensions,
	toMemberExtensions,
	toWithdrawalDialog,
} from "../services/hub-commands.mapper";
import { HubCommandsServiceToken } from "../services/hub-commands.service";

/**
 * Settings → Hub → Commands (#738): the hub's own commands by extension, the default set first. An admin sees every
 * extension the hub holds (`list_hub_extensions`) with its version and who offered it, a switch per command and Withdraw
 * for an offered extension (which confirms first); a member sees the commands they have (`list_commands`), read-only. The
 * hub decides who is an admin (`me.user.role`) and refuses anyone else; the page only offers the controls. Both lists
 * follow `command.turned_off`, `command.turned_on`, `extension.withdrawn` and `extension.offered`.
 */
export function useHubCommandsSettings() {
	const service = useInjected(HubCommandsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const isAdmin = useSessionRepository().me?.user.role === "admin";
	const extensions = useHubExtensionsRepository();
	const stale = useHubExtensionsStaleRepository();
	const people = useHubCommandPeopleRepository();
	const withdrawal = useWithdrawalRepository(scope);
	const load = useLoadStatusRepository(scope, "extensions");
	const switching = useRequestStatusRepository(scope, "switch") === "pending";
	const catalog = useHubCatalog();

	const readExtensions = () =>
		void scopes.track(scope, "extensions", () => service.loadExtensions());

	// biome-ignore lint/correctness/useExhaustiveDependencies: `readExtensions` is the same read every render
	useEffect(() => {
		if (isAdmin) {
			readExtensions();
			void service.loadPeople();
		}
		return () => void scopes.end(scope);
	}, [isAdmin, scopes, scope, service]);

	// An extension was offered: the hub decides which switches a newer version keeps, so the list is read again.
	// biome-ignore lint/correctness/useExhaustiveDependencies: `stale` is what asks for the read
	useEffect(() => {
		if (isAdmin && stale) {
			readExtensions();
		}
	}, [isAdmin, stale]);

	const rows = isAdmin
		? toAdminExtensions(extensions ?? [], people)
		: toMemberExtensions(catalog.viewModel.commands);
	const status = isAdmin ? (extensions ? ("ready" as const) : load) : catalog.viewModel.status;
	const dialog = toWithdrawalDialog(withdrawal);
	const dropWithdrawal = () =>
		void actions.runById("hubCommands.cancelWithdraw", contextOf({ scope }));

	return {
		viewModel: {
			isAdmin,
			status,
			extensions: rows,
			empty: !isAdmin && status === "ready" && rows.length === 0,
			noOffers: isAdmin && status === "ready" && rows.every((row) => !row.canWithdraw),
			switching,
			withdrawalOpen: withdrawal !== null,
			withdrawalTitle: dialog.title,
			withdrawalDescription: dialog.description,
		},
		handlers: {
			onRetry: () => {
				if (isAdmin) {
					void scopes.track(scope, "extensions", () => service.loadExtensions());
				} else {
					catalog.handlers.onRetry();
				}
			},
			// The switch moves when `command.turned_*` arrives; a failure raises the hub's hint as a notice.
			onSwitch: (extensionId: string, commandId: string, enabled: boolean) =>
				void scopes.track(scope, "switch", () =>
					actions.request(
						"hubCommands.setEnabled",
						contextOf({ extensionId, commandId, enabled: String(enabled) }),
					),
				),
			onAskWithdraw: (extensionId: string, name: string) =>
				void actions.runById("hubCommands.askWithdraw", contextOf({ scope, extensionId, name })),
			onCancelWithdraw: dropWithdrawal,
			onConfirmWithdraw: () => {
				if (!withdrawal) {
					return;
				}
				dropWithdrawal();
				void actions.runById(
					"hubCommands.withdraw",
					contextOf({ extensionId: withdrawal.extensionId, confirmed: "true" }),
				);
			},
		},
	};
}

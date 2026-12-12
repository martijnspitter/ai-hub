import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useConnectionDraftRepository,
	useConnectionRevocationRepository,
	useConnectionsRepository,
	useMasterKeyMissingRepository,
} from "../repositories/use-connections.repository";
import {
	toBlockedNotice,
	toConnectionCards,
	toConnectionDialog,
	toRevokeDialog,
} from "../services/connections.mapper";
import { ConnectionsServiceToken } from "../services/connections.service";
import type { ConnectionField } from "../types/connections.types";

/**
 * How often the page reads the connections again while it is open: whether the webhooks reach the hub (#651) comes from
 * deliveries no client sees as events (`connection.event_received` is internal).
 */
const REREAD_MS = 2 * 60_000;

/**
 * Settings → Hub → Connections (#650): a card per service (GitHub, Linear), Connect… and Revoke… for admins, and what
 * the hub answered. The page follows `connection.created` and `connection.revoked`, so a connection made with the CLI
 * shows up without a reload, and reads the connections again every few minutes for whether the webhooks reach the hub
 * (#651); each read draws the card again, so the line's "now" moves with it. The Connect dialog's draft (the only place a secret lives) belongs to this view's scope
 * and goes with it.
 */
export function useConnections() {
	const service = useInjected(ConnectionsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const connections = useConnectionsRepository();
	const blocked = useMasterKeyMissingRepository();
	const draft = useConnectionDraftRepository(scope);
	const revocation = useConnectionRevocationRepository(scope);
	const load = useLoadStatusRepository(scope, "connections");
	const connecting = useRequestStatusRepository(scope, "connect") === "pending";

	useEffect(() => {
		const read = () => void scopes.track(scope, "connections", () => service.loadConnections());
		read();
		const again = setInterval(read, REREAD_MS);
		return () => {
			clearInterval(again);
			void scopes.end(scope);
		};
	}, [scopes, scope, service]);

	const revoke = toRevokeDialog(revocation);
	const closeDialog = () => void actions.runById("connections.cancelCompose", contextOf({ scope }));
	const dropRevocation = () =>
		void actions.runById("connections.cancelRevoke", contextOf({ scope }));

	const connect = async () => {
		if (!draft || connecting) {
			return;
		}
		const result = await scopes.track(scope, "connect", () =>
			actions.request(
				"connections.create",
				contextOf({
					kind: draft.kind,
					appId: draft.appId,
					installationId: draft.installationId,
					privateKey: draft.privateKey,
					apiKey: draft.apiKey,
					webhookSecret: draft.webhookSecret,
				}),
			),
		);
		if (result.ok) {
			closeDialog();
			return;
		}
		const { code, title, hint } = result.failure;
		if (code === "connection_exists") {
			// Another admin was faster: the card shows their connection, the dialog has nothing left to do.
			closeDialog();
			void scopes.track(scope, "connections", () => service.loadConnections());
			return;
		}
		void service.changeDraft(scope, { failure: { code, title, hint: hint ?? "" } });
	};

	return {
		viewModel: {
			status: connections ? ("ready" as const) : load,
			cards: toConnectionCards(connections ?? [], Date.now()),
			blocked: blocked ? toBlockedNotice(blocked) : null,
			canConnect: blocked === null,
			dialog: draft ? toConnectionDialog(draft, window.location.origin) : null,
			connecting,
			revokeOpen: revocation !== null,
			revokeTitle: revoke.title,
			revokeDescription: revoke.description,
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "connections", () => service.loadConnections()),
			onCompose: (data: Readonly<Record<string, string>>) =>
				void actions.runById("connections.compose", contextOf({ scope, ...data })),
			onCloseDialog: closeDialog,
			onFieldChange: (field: ConnectionField, value: string) =>
				void service.changeDraft(scope, { [field]: value }),
			onPickKey: (file: Blob) => void service.changeDraftFile(scope, file),
			onGenerate: () => void actions.runById("connections.generateSecret", contextOf({ scope })),
			onCopy: async (text: string) =>
				(await actions.runById("code.copy", contextOf({ text })))?.ok === true,
			onConnect: () => void connect(),
			onAskRevoke: (data: Readonly<Record<string, string>>) =>
				void actions.runById("connections.askRevoke", contextOf({ scope, ...data })),
			onCancelRevoke: dropRevocation,
			onConfirmRevoke: () => {
				if (!revocation) {
					return;
				}
				dropRevocation();
				void actions.runById("connections.revoke", contextOf({ id: revocation.id }));
			},
		},
	};
}

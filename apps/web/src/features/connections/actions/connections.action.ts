import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { ChangeConnectionDraftCommand } from "../commands/change-connection-draft.command";
import { ChangeConnectionRevocationCommand } from "../commands/change-connection-revocation.command";
import { CreateConnectionCommand, connectionKindOf } from "../commands/create-connection.command";
import { GenerateWebhookSecretCommand } from "../commands/generate-webhook-secret.command";
import { RevokeConnectionCommand } from "../commands/revoke-connection.command";
/**
 * The org's connections in Settings → Hub → Connections (#650). Admins only: the hub decides (`admin_required`), the
 * page only offers these to the ones it knows are admins.
 *
 * - `connections.compose` opens the Connect dialog of a service (`scope`, `kind`); `connections.cancelCompose` (`scope`)
 *   closes it and with it every secret typed into it; `connections.generateSecret` (`scope`) fills in a random webhook secret.
 * - `connections.create` connects (`kind` and what that service needs). The dialog shows the hub's problems on their
 *   fields, so a failure raises no notice (and the secrets never reach one).
 * - `connections.askRevoke` asks to confirm (`scope`, `id`, `kind`); `connections.cancelRevoke` (`scope`) drops the
 *   question; `connections.revoke` (`id`) is the confirmation.
 */
export const connectionsActions = [
	defineAction({
		id: "connections.compose",
		group: "preferences",
		label: "actions.connections.compose",
		where: "global",
		command: ({ data }) => {
			const kind = connectionKindOf(data.kind);
			return data.scope && kind
				? ChangeConnectionDraftCommand({ scope: data.scope, change: { kind } })
				: null;
		},
	}),
	defineAction({
		id: "connections.cancelCompose",
		group: "preferences",
		label: "actions.connections.cancelCompose",
		where: "global",
		command: ({ data }) =>
			data.scope ? ChangeConnectionDraftCommand({ scope: data.scope, change: null }) : null,
	}),
	defineAction({
		id: "connections.generateSecret",
		group: "preferences",
		label: "actions.connections.generateSecret",
		where: "global",
		command: ({ data }) =>
			data.scope ? GenerateWebhookSecretCommand({ scope: data.scope }) : null,
	}),
	defineAction({
		id: "connections.create",
		group: "preferences",
		label: "actions.connections.create",
		where: "global",
		command: ({ data }) => {
			const kind = connectionKindOf(data.kind);
			return kind
				? withQuietFailure(
						CreateConnectionCommand({
							kind,
							appId: data.appId ?? "",
							installationId: data.installationId ?? "",
							privateKey: data.privateKey ?? "",
							apiKey: data.apiKey ?? "",
							webhookSecret: data.webhookSecret ?? "",
						}),
					)
				: null;
		},
	}),
	defineAction({
		id: "connections.askRevoke",
		group: "preferences",
		label: "actions.connections.askRevoke",
		where: "global",
		command: ({ data }) =>
			data.scope && data.id && data.kind
				? ChangeConnectionRevocationCommand({
						scope: data.scope,
						revocation: { id: data.id, kind: data.kind },
					})
				: null,
	}),
	defineAction({
		id: "connections.cancelRevoke",
		group: "preferences",
		label: "actions.connections.cancelRevoke",
		where: "global",
		command: ({ data }) =>
			data.scope
				? ChangeConnectionRevocationCommand({ scope: data.scope, revocation: null })
				: null,
	}),
	defineAction({
		id: "connections.revoke",
		group: "preferences",
		label: "actions.connections.revoke",
		where: "global",
		command: ({ data }) => (data.id ? RevokeConnectionCommand({ id: data.id }) : null),
	}),
];

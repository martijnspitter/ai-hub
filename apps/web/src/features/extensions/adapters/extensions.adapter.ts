import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { toCatalogCommand } from "../services/catalog.mapper";
import type { CatalogCommand, RunCommandRequest } from "../types/extensions.types";

export interface IExtensionsAdapter {
	/** The hub's own commands and those of the extensions you linked (`list_commands`). */
	listCommands(): Promise<CatalogCommand[]>;
	/** Queues a command invocation for your agent (`run_command`); what happens next arrives as `command.*` events. */
	runCommand(request: RunCommandRequest, key: string): Promise<void>;
}

export const ExtensionsAdapterToken = createToken<IExtensionsAdapter>("ExtensionsAdapter");

export function createExtensionsAdapter(client: HubApiClient): IExtensionsAdapter {
	return {
		async listCommands() {
			const page = await unwrap(client.GET("/me/commands"));
			return page.data.map((c) =>
				toCatalogCommand({ id: c.extension_id, name: c.extension_name }, c, c.source),
			);
		},
		async runCommand({ extensionId, commandId, thread, args }, key) {
			await unwrap(
				client.POST("/me/extensions/{extension_id}/commands/{command_id}/invocations", {
					params: {
						path: { extension_id: extensionId, command_id: commandId },
						header: { "Idempotency-Key": key },
					},
					body: { thread, args: { ...args } },
				}),
			);
		},
	};
}

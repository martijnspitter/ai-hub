import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import { type OverviewReference, toOverviewReference } from "@/features/references";
import { toCatalogCommand } from "../services/catalog.mapper";
import type { CatalogCommand, RunCommandRequest } from "../types/extensions.types";

export interface IExtensionsAdapter {
	/** The hub's own commands and those of the extensions you linked (`list_commands`). */
	listCommands(): Promise<CatalogCommand[]>;
	/**
	 * Queues a command invocation for your agent (`run_command`); what happens next arrives as `command.*` events. Resolves to
	 * the thread it runs in: the new one when `request.space` made it, "" for an invocation that belongs to none.
	 */
	runCommand(request: RunCommandRequest, key: string): Promise<string>;
	/** The thread's pull requests and issues, as its Overview lists them (`get_thread_overview`): what a reference argument offers. */
	threadReferences(threadId: string): Promise<OverviewReference[]>;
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
		async runCommand({ extensionId, commandId, thread, args, space, title, repo }, key) {
			const invocation = await unwrap(
				client.POST("/me/extensions/{extension_id}/commands/{command_id}/invocations", {
					params: {
						path: { extension_id: extensionId, command_id: commandId },
						header: { "Idempotency-Key": key },
					},
					body: space
						? {
								space,
								...(title ? { title } : {}),
								...(repo ? { repo } : {}),
								args: { ...args },
							}
						: { thread, args: { ...args } },
				}),
			);
			return invocation.thread_id ?? "";
		},
		async threadReferences(threadId) {
			const overview = await unwrap(
				client.GET("/threads/{thread_id}/overview", {
					params: { path: { thread_id: threadId }, query: { activity_limit: 0 } },
				}),
			);
			return overview.references.map(toOverviewReference);
		},
	};
}

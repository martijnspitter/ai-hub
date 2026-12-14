import { type HubApiClient, unwrap, unwrapNoContent } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { HubExtension } from "../types/hub-commands.types";

type HubExtensionResponse = components["schemas"]["HubExtension"];

export interface IHubCommandsAdapter {
	/** The hub's extensions, the default set first, every command with its prompt and switch (`list_hub_extensions`, admins). */
	listHubExtensions(): Promise<HubExtension[]>;
	/** Everyone in the org by id and name (`list_users`), to say who offered an extension. */
	listPeople(): Promise<{ id: string; name: string }[]>;
	/** Turns one of the hub's commands off or on for everyone (`set_command_enabled`); it arrives as `command.turned_*`. */
	setCommandEnabled(
		extensionId: string,
		commandId: string,
		enabled: boolean,
		key: string,
	): Promise<void>;
	/** Takes an offered extension off the hub (`withdraw_extension`); it arrives as `extension.withdrawn`. */
	withdrawExtension(extensionId: string, key: string): Promise<void>;
}

export const HubCommandsAdapterToken = createToken<IHubCommandsAdapter>("HubCommandsAdapter");

const PAGE_SIZE = 100;

function toHubExtension(extension: HubExtensionResponse): HubExtension {
	return {
		id: extension.id,
		name: extension.name,
		version: extension.version,
		isDefault: extension.default,
		offeredBy: extension.offered_by ?? null,
		offeredAt: extension.offered_at ?? null,
		commands: extension.commands.map((command) => ({
			id: command.id,
			title: command.title,
			description: command.description,
			prompt: command.prompt,
			enabled: command.enabled,
		})),
	};
}

export function createHubCommandsAdapter(client: HubApiClient): IHubCommandsAdapter {
	return {
		async listHubExtensions() {
			// One page: a hub holds the default set and at most 20 offered extensions.
			const page = await unwrap(client.GET("/admin/extensions"));
			return page.data.map(toHubExtension);
		},
		async listPeople() {
			const people: { id: string; name: string }[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/users", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				);
				people.push(...page.data.map((user) => ({ id: user.id, name: user.display_name })));
				after = page.next_cursor ?? undefined;
			} while (after);
			return people;
		},
		async setCommandEnabled(extensionId, commandId, enabled, key) {
			await unwrap(
				client.POST("/admin/extensions/{extension_id}/commands/{command_id}/enabled", {
					params: {
						path: { extension_id: extensionId, command_id: commandId },
						header: { "Idempotency-Key": key },
					},
					body: { enabled },
				}),
			);
		},
		async withdrawExtension(extensionId, key) {
			await unwrapNoContent(
				client.DELETE("/admin/extensions/{extension_id}", {
					params: { path: { extension_id: extensionId }, header: { "Idempotency-Key": key } },
				}),
			);
		},
	};
}

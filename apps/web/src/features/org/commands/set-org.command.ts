import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IOrgAdapter } from "../adapters/org.adapter";
import type { OrgChange } from "../types/org.types";

/**
 * operationId `set_org` (admins, person-only): changes the Org's name and/or allow-list. `version` is the settings'
 * version, the `If-Match`; a stale one is 412 `org_version_mismatch`. The settings change in the store when `org.named` or
 * `org.allow_list_changed` arrive on the event stream, never from here.
 */
export const SetOrgCommand = defineCommand<{ change: OrgChange; version: number }, void>(
	"set_org",
	"remote",
);

export function createSetOrgHandler(
	adapter: IOrgAdapter,
): CommandHandler<ReturnType<typeof SetOrgCommand>> {
	return async (command) => {
		await adapter.setOrg(
			command.payload.change,
			command.payload.version,
			idempotencyKeyOf(command),
		);
	};
}

/** A list as an action context carries it (strings only): one value per line. */
export function orgListOf(text: string): string[] {
	return text === "" ? [] : text.split("\n");
}

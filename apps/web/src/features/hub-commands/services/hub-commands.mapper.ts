import { translate } from "@/core/i18n/translate";
import type { CatalogCommand } from "@/features/extensions";
import type {
	HubCommandRowViewModel,
	HubExtension,
	HubExtensionViewModel,
	Withdrawal,
} from "../types/hub-commands.types";

const dayFormat = new Intl.DateTimeFormat("en-US", {
	year: "numeric",
	month: "short",
	day: "numeric",
	timeZone: "UTC",
});

interface CommandLike {
	readonly extensionId: string;
	readonly id: string;
	readonly title: string;
	readonly description: string;
	readonly prompt: string;
	readonly enabled: boolean;
}

/** The ids two of the listed commands share: those are typed with their extension (`/hub/review`). */
function sharedIds(commands: readonly CommandLike[]): ReadonlySet<string> {
	const seen = new Set<string>();
	const shared = new Set<string>();
	for (const command of commands) {
		(seen.has(command.id) ? shared : seen).add(command.id);
	}
	return shared;
}

function toRows(commands: readonly CommandLike[]): Map<string, HubCommandRowViewModel[]> {
	const shared = sharedIds(commands);
	const byExtension = new Map<string, HubCommandRowViewModel[]>();
	for (const command of commands) {
		const rows = byExtension.get(command.extensionId) ?? [];
		rows.push({
			key: `${command.extensionId}/${command.id}`,
			extensionId: command.extensionId,
			commandId: command.id,
			title: command.title,
			description: command.description,
			slash: shared.has(command.id) ? `/${command.extensionId}/${command.id}` : `/${command.id}`,
			prompt: command.prompt,
			enabled: command.enabled,
			switchLabel: command.title,
			state: translate(command.enabled ? "hubCommands.on" : "hubCommands.off"),
		});
		byExtension.set(command.extensionId, rows);
	}
	return byExtension;
}

/**
 * What an admin sees (#738): every extension the hub holds, the default set first as the hub lists them, each with its
 * version, who offered it and when (an offered one, which they may withdraw), and every command with its switch.
 */
export function toAdminExtensions(
	extensions: readonly HubExtension[],
	people: Readonly<Record<string, string>>,
): HubExtensionViewModel[] {
	const rows = toRows(
		extensions.flatMap((extension) =>
			extension.commands.map((command) => ({ ...command, extensionId: extension.id })),
		),
	);
	return extensions.map((extension) => {
		const when = extension.offeredAt ? dayFormat.format(new Date(extension.offeredAt)) : "";
		const who = extension.offeredBy ? people[extension.offeredBy] : undefined;
		let offered = "";
		if (!extension.isDefault && when !== "") {
			offered = who
				? translate("hubCommands.offeredBy", { who, when })
				: translate("hubCommands.offered", { when });
		}
		return {
			id: extension.id,
			name: extension.name,
			version: translate("hubCommands.version", { version: extension.version }),
			badge: extension.isDefault ? translate("hubCommands.default") : "",
			offered,
			offeredAt: extension.isDefault ? null : extension.offeredAt,
			canWithdraw: !extension.isDefault,
			withdrawLabel: translate("hubCommands.withdrawLabel", { name: extension.name }),
			commands: rows.get(extension.id) ?? [],
		};
	});
}

/**
 * What a member sees (#738): the hub's commands they have (`list_commands`, `source: hub`: those that are on), by
 * extension in the hub's order, read-only. The default set is the extension `hub`.
 */
export function toMemberExtensions(commands: readonly CatalogCommand[]): HubExtensionViewModel[] {
	const hub = commands.filter((command) => command.source === "hub");
	const rows = toRows(hub.map((command) => ({ ...command, enabled: true })));
	const names = new Map<string, string>();
	for (const command of hub) {
		if (!names.has(command.extensionId)) {
			names.set(command.extensionId, command.extensionName);
		}
	}
	return [...names].map(([id, name]) => ({
		id,
		name,
		version: "",
		badge: id === "hub" ? translate("hubCommands.default") : "",
		offered: "",
		offeredAt: null,
		canWithdraw: false,
		withdrawLabel: "",
		commands: rows.get(id) ?? [],
	}));
}

/** What the dialog says while an admin confirms a withdrawal. */
export function toWithdrawalDialog(withdrawal: Withdrawal | null): {
	title: string;
	description: string;
} {
	return withdrawal
		? {
				title: translate("hubCommands.withdrawTitle", { name: withdrawal.name }),
				description: translate("hubCommands.withdrawLost"),
			}
		: { title: "", description: "" };
}

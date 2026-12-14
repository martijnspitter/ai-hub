/** One command of an extension the hub holds, with its prompt and its switch (`list_hub_extensions`, glossary: Command). */
interface HubCommand {
	readonly id: string;
	readonly title: string;
	readonly description: string;
	/** The Markdown the invoker's agent follows, placeholders as written. */
	readonly prompt: string;
	/** On for everyone, or turned off by an admin (`set_command_enabled`). */
	readonly enabled: boolean;
}

/**
 * An extension the hub holds (ADR-0038 amendment 1, #738, glossary: Extension): the default set that ships with the hub
 * (`hub`) or one an admin offered with `hub extension offer <folder>`.
 */
export interface HubExtension {
	readonly id: string;
	readonly name: string;
	readonly version: string;
	/** The default set: it can't be withdrawn, only its commands turned off. */
	readonly isDefault: boolean;
	/** The admin (`usr_…`) who offered this version; null for the default set. */
	readonly offeredBy: string | null;
	readonly offeredAt: string | null;
	readonly commands: HubCommand[];
}

/** What an admin is asked to confirm before an offered extension leaves everyone's commands. */
export interface Withdrawal {
	readonly extensionId: string;
	readonly name: string;
}

/** One command as Settings → Hub → Commands lists it: with its switch for an admin, read-only for a member. */
export interface HubCommandRowViewModel {
	/** `<extension>/<command>`. */
	readonly key: string;
	readonly extensionId: string;
	readonly commandId: string;
	readonly title: string;
	readonly description: string;
	/** How it is typed in the composer: `/standup`. */
	readonly slash: string;
	readonly prompt: string;
	readonly enabled: boolean;
	/** The switch's name: the command's title. */
	readonly switchLabel: string;
	/** "On" or "Off", next to the switch. */
	readonly state: string;
}

/** One extension as Settings → Hub → Commands lists it, with its commands. */
export interface HubExtensionViewModel {
	readonly id: string;
	readonly name: string;
	/** "v1.2.0"; "" where the page doesn't know it (a member's list). */
	readonly version: string;
	/** "Default" for the set that ships with the hub, "" otherwise. */
	readonly badge: string;
	/** "Offered by Anna · Dec 15, 2026"; "" for the default set and in a member's list. */
	readonly offered: string;
	readonly offeredAt: string | null;
	/** An admin may withdraw it (an offered one). */
	readonly canWithdraw: boolean;
	readonly withdrawLabel: string;
	readonly commands: readonly HubCommandRowViewModel[];
}

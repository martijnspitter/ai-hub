/** An admin changed the hub's own commands (#738): offered or withdrew an extension, turned a command off or on. */
export const EXTENSION_OFFERED = "extension.offered";
export const EXTENSION_WITHDRAWN = "extension.withdrawn";
export const COMMAND_TURNED_OFF = "command.turned_off";
export const COMMAND_TURNED_ON = "command.turned_on";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const hubCommandsEventTypes = [
	EXTENSION_OFFERED,
	EXTENSION_WITHDRAWN,
	COMMAND_TURNED_OFF,
	COMMAND_TURNED_ON,
] as const;

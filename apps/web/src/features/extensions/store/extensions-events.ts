/** The extension catalog changed (your own unit's): a link, or an unlink. */
export const EXTENSION_REGISTERED = "extension.registered";
export const EXTENSION_UNLINKED = "extension.unlinked";
/**
 * The hub's own commands changed for everyone (#738): an admin offered or withdrew an extension, or turned one of its
 * commands off or on. The catalog drops what is surely gone and is read again.
 */
export const EXTENSION_OFFERED = "extension.offered";
export const EXTENSION_WITHDRAWN = "extension.withdrawn";
export const COMMAND_TURNED_OFF = "command.turned_off";
export const COMMAND_TURNED_ON = "command.turned_on";
/** The life of a command invocation: queued, taken by the daemon, finished. */
export const COMMAND_INVOKED = "command.invoked";
export const COMMAND_STARTED = "command.started";
export const COMMAND_FINISHED = "command.finished";
/** The invocation's agent posted its result card (ADR-0038 amendment 2), or replaced it in place. */
export const COMMAND_RESULT_POSTED = "command.result_posted";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const extensionsEventTypes = [
	EXTENSION_REGISTERED,
	EXTENSION_UNLINKED,
	EXTENSION_OFFERED,
	EXTENSION_WITHDRAWN,
	COMMAND_TURNED_OFF,
	COMMAND_TURNED_ON,
	COMMAND_INVOKED,
	COMMAND_STARTED,
	COMMAND_FINISHED,
	COMMAND_RESULT_POSTED,
] as const;

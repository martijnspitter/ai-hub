/** The extension catalog changed (your own unit's): a link, or an unlink. */
export const EXTENSION_REGISTERED = "extension.registered";
export const EXTENSION_UNLINKED = "extension.unlinked";
/** The life of a command invocation: queued, taken by the daemon, finished. */
export const COMMAND_INVOKED = "command.invoked";
export const COMMAND_STARTED = "command.started";
export const COMMAND_FINISHED = "command.finished";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const extensionsEventTypes = [
	EXTENSION_REGISTERED,
	EXTENSION_UNLINKED,
	COMMAND_INVOKED,
	COMMAND_STARTED,
	COMMAND_FINISHED,
] as const;

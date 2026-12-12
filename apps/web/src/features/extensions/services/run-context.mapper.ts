import { runArgKey } from "../commands/run-command.command";

/**
 * What an action's context (strings only) carries for `extensions.run`: the command, the thread it runs in and each
 * argument as `arg.<id>`. The same shape from the command centre, the form and the composer.
 */
export function toRunContext(request: {
	readonly extensionId: string;
	readonly commandId: string;
	readonly threadId: string;
	readonly args: Readonly<Record<string, string>>;
	/** Asked from a form: it shows a refusal itself, so no notice. */
	readonly form?: boolean;
}): Record<string, string> {
	return {
		extensionId: request.extensionId,
		commandId: request.commandId,
		threadId: request.threadId,
		...(request.form ? { form: "true" } : {}),
		...Object.fromEntries(
			Object.entries(request.args).map(([id, value]) => [runArgKey(id), value]),
		),
	};
}

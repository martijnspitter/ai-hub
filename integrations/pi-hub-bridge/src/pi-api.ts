// The subset of pi's extension API (@earendil-works/pi-coding-agent 1.6, docs/extensions.md) the bridge uses.
// Declared here so the workspace doesn't install pi and its provider SDKs only for type-checking; pi passes its
// real ExtensionAPI, which has these members with these signatures.

export interface PiUi {
	notify(message: string, type?: "info" | "warning" | "error"): void;
	setStatus(key: string, text: string | undefined): void;
}

export interface PiContext {
	ui: PiUi;
	hasUI: boolean;
	cwd: string;
}

export interface PiSessionStartEvent {
	reason: "startup" | "reload" | "new" | "resume" | "fork";
}

export interface PiAutocompleteItem {
	value: string;
	label: string;
	description?: string;
}

export interface PiExtensionApi {
	on(
		event: "session_start",
		handler: (event: PiSessionStartEvent, ctx: PiContext) => unknown,
	): () => void;
	on(event: "session_shutdown", handler: (event: unknown, ctx: PiContext) => unknown): () => void;
	registerCommand(
		name: string,
		options: {
			description?: string;
			getArgumentCompletions?: (prefix: string) => PiAutocompleteItem[] | null;
			handler: (args: string, ctx: PiContext) => Promise<void>;
		},
	): void;
	sendMessage<T = unknown>(
		message: { customType: string; content: string; display: boolean; details?: T },
		options?: { triggerTurn?: boolean; deliverAs?: "steer" | "followUp" | "nextTurn" },
	): void;
	getSessionName(): string | undefined;
}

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
	sessionManager: { getSessionId(): string };
}

/** A tool call's result, after the tool ran (`tool_result`). */
export interface PiToolResultEvent {
	toolName: string;
	input: unknown;
	content: Array<{ type: string; text?: string }>;
	isError: boolean;
}

export interface PiSessionStartEvent {
	reason: "startup" | "reload" | "new" | "resume" | "fork";
}

export interface PiAutocompleteItem {
	value: string;
	label: string;
	description?: string;
}

/** What a tool returns: `content` goes to the model, `details` is stored with the result. */
export interface PiToolResult {
	content: Array<{ type: "text"; text: string }>;
	details: unknown;
}

/**
 * A tool the model can call (docs/extensions.md, "Custom Tools"). `parameters` is a JSON Schema (pi validates the
 * arguments with it, TypeBox or not), so `execute` gets the validated arguments as a plain object. Throwing reports
 * an error result to the model.
 */
export interface PiToolDefinition {
	name: string;
	label: string;
	description: string;
	promptSnippet?: string;
	promptGuidelines?: string[];
	parameters: Record<string, unknown>;
	/** false: registered inactive; `--tools`, the `defaultTools` setting or `pi.setActiveTools()` activates it. */
	defaultActive?: boolean;
	execute(
		toolCallId: string,
		params: Record<string, unknown>,
		signal: AbortSignal | undefined,
		onUpdate: unknown,
		ctx: PiContext,
	): Promise<PiToolResult>;
}

export interface PiExtensionApi {
	on(
		event: "session_start",
		handler: (event: PiSessionStartEvent, ctx: PiContext) => unknown,
	): () => void;
	on(event: "session_shutdown", handler: (event: unknown, ctx: PiContext) => unknown): () => void;
	on(
		event: "tool_result",
		handler: (event: PiToolResultEvent, ctx: PiContext) => unknown,
	): () => void;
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
	registerTool(tool: PiToolDefinition): void;
}

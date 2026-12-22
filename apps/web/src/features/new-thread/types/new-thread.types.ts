import type { FormEvent, KeyboardEvent } from "react";
import type { Actor } from "@/features/channels";
import type { FormFieldViewModel, FormRefusal } from "@/features/extensions";

/** Start with a message, or with a command (#769). */
type NewThreadMode = "message" | "command";

/**
 * What is typed into the New thread form of one channel, and whether the form is open. It stays when the form is
 * closed without starting a thread (a draft is not thrown away by `Esc`) and goes when a thread started.
 */
export interface NewThreadDraft {
	readonly open: boolean;
	readonly mode: NewThreadMode;
	/** The first line of the thread. */
	readonly title: string;
	/** Markdown under the title; optional. */
	readonly message: string;
	/** The repo chosen for this thread; "" follows the channel's. */
	readonly repo: string;
	/** Mention your agent, so it takes the thread at once. */
	readonly askAgent: boolean;
	/** The command, as the catalog names it (`extensionId` and `commandId`), when the mode is `command`. */
	readonly extensionId: string;
	readonly commandId: string;
	/** Argument id → text; an argument that was not touched has no entry (its default shows). */
	readonly values: Readonly<Record<string, string>>;
	/** Start was pressed once: from then on what is missing shows. */
	readonly tried: boolean;
	/** What the hub refused the last start with, shown on its field or above the buttons. */
	readonly refusal: FormRefusal | null;
}

/** A form nobody has typed into, closed. A started thread, or a reset, puts a channel's draft back to it. */
export const emptyDraft: NewThreadDraft = {
	open: false,
	mode: "message",
	title: "",
	message: "",
	repo: "",
	askAgent: false,
	extensionId: "",
	commandId: "",
	values: {},
	tried: false,
	refusal: null,
};

export interface NewThreadDraftChange {
	/** The channel's name: one form per channel. */
	readonly channel: string;
	readonly change: Partial<NewThreadDraft>;
}

/** Who the form acts as: you, for the optimistic message, and your agent, for "Ask my agent". */
export interface NewThreadMe {
	readonly actor: Actor;
	readonly agentHandle: string;
	readonly agentName: string;
}

/** The command mode of the form: the command, its arguments as the argument form draws them, and the line it starts with. */
export interface CommandFormViewModel {
	/** `<extension>/<command>`: what the select holds. */
	readonly id: string;
	readonly commands: readonly { readonly value: string; readonly label: string }[];
	readonly fields: readonly FormFieldViewModel[];
	/** "/review acme/web-app#812": what the root's second line says. */
	readonly line: string;
}

/** The form as it is drawn: the same fields in every state; the live form and the workshop's specimens fill it. */
export interface NewThreadFormViewModel {
	readonly mode: NewThreadMode;
	readonly title: string;
	readonly titlePlaceholder: string;
	readonly titleError: string;
	/** The title field shows the focus ring, as it does when the form opens (the specimens; the live one has the real focus). */
	readonly titleFocused: boolean;
	/** How long the title may be (the thread's title is the first line, `toThreadTitle`). */
	readonly titleMax: number;
	readonly message: string;
	/** How long the whole first message may be. */
	readonly messageMax: number;
	readonly messageError: string;
	/** "acme/api" */
	readonly repo: string;
	/** The repo of the channel, which the form starts with. */
	readonly channelRepo: string;
	readonly repoError: string;
	readonly askAgent: boolean;
	readonly agentName: string;
	readonly command: CommandFormViewModel | null;
	/** What the hub refused that sits on no field; "" when nothing. */
	readonly refusal: string;
	readonly sending: boolean;
}

/** What the form's controls do; the specimens' do nothing. */
export interface NewThreadHandlers {
	readonly onTitleChange: (title: string) => void;
	readonly onMessageChange: (message: string) => void;
	readonly onModeChange: (mode: string) => void;
	readonly onCommandChange: (id: string) => void;
	readonly onArgumentChange: (id: string, value: string) => void;
	readonly onChooseRepo: () => void;
	readonly onResetRepo: () => void;
	readonly onToggleAgent: (checked: boolean) => void;
	readonly onSubmit: (event: FormEvent<HTMLFormElement>) => void;
	/** `⌘↵` in the first message (the Markdown editor handles that key itself): start the thread. */
	readonly onSend: () => void;
	/** `⌘↵` anywhere else in the form starts the thread. */
	readonly onKeyDown: (event: KeyboardEvent<HTMLFormElement>) => void;
	readonly onCancel: () => void;
}

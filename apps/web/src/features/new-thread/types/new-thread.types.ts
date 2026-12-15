import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** What the form shows: nothing typed yet, a message, a command, or a refusal because the title is missing. */
export type FormState = "empty" | "filled" | "command" | "error";

/** One person in the channel header's row of members. */
export interface MemberViewModel {
	readonly key: string;
	readonly name: string;
	readonly handle: string;
	readonly shape: "round" | "hexagon";
	readonly initials: string | null;
	readonly unit: string;
}

/** One thread of the channel's list: its first line, who started it, how it went on. */
export interface ThreadRowViewModel {
	readonly key: string;
	readonly title: string;
	/** "Anna · 6 replies · 12:40" */
	readonly byline: string;
	readonly unreadCount: number;
	readonly unreadLabel: string;
	readonly stateLabel: string | null;
}

/** The channel the specimens draw: what its header and its list show. */
export interface ChannelSample {
	readonly name: string;
	readonly topic: string;
	readonly repo: string;
	readonly shown: readonly MemberViewModel[];
	readonly more: readonly MemberViewModel[];
	readonly moreText: string;
	readonly moreLabel: string;
	readonly threads: readonly ThreadRowViewModel[];
}

/** A pull request the command's argument can take, as the argument form offers it. */
export interface ReferencePickViewModel {
	readonly key: string;
	readonly tag: ReferenceTagViewModel;
	readonly title: string;
	readonly selected: boolean;
}

/** The command mode of the form: the command, its arguments, and the thread's first lines it makes. */
export interface CommandFormViewModel {
	/** "review" */
	readonly id: string;
	readonly commands: readonly { readonly value: string; readonly label: string }[];
	readonly picks: readonly ReferencePickViewModel[];
	readonly reference: string;
	readonly focus: string;
	readonly focusOptions: readonly { readonly value: string; readonly label: string }[];
	/** "/review acme/web-app#812": what the root's second line says. */
	readonly line: string;
}

/** One state of the form: the same fields, filled as the state says. */
export interface NewThreadFormViewModel {
	readonly key: FormState;
	/** The caption of the specimen: "Empty", "Filled", "With a command", "Title missing". */
	readonly caption: string;
	readonly mode: "message" | "command";
	readonly title: string;
	readonly titlePlaceholder: string;
	readonly titleError: string;
	/** The title field has the focus, as it does when the form opens. */
	readonly titleFocused: boolean;
	readonly message: string;
	/** "acme/api" */
	readonly repo: string;
	/** The repo of the channel, which the form starts with. */
	readonly channelRepo: string;
	readonly askAgent: boolean;
	readonly agentName: string;
	readonly command: CommandFormViewModel | null;
}

/** A way to cost a place for the form: what it does to the focus, a phone and the keyboard. */
interface VariantCostViewModel {
	readonly key: "focus" | "phone" | "keyboard";
	readonly label: string;
	readonly text: string;
}

/** Where the form lives. */
export interface PlaceViewModel {
	readonly key: "dialog" | "inline" | "panel";
	readonly letter: string;
	/** "A · Dialog" */
	readonly heading: string;
	readonly name: string;
	readonly description: string;
	readonly costs: readonly VariantCostViewModel[];
}

export interface NewThreadSpecimens {
	readonly title: string;
	readonly description: string;
	readonly channel: ChannelSample;
	readonly emptyChannel: ChannelSample;
	readonly forms: Readonly<Record<FormState, NewThreadFormViewModel>>;
	readonly places: readonly PlaceViewModel[];
}

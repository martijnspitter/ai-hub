import type { NewThreadFormViewModel } from "@/features/new-thread";

/** What a specimen of the form shows: nothing typed yet, a message, a command, or a refusal because the title is missing. */
export type FormState = "empty" | "filled" | "command" | "error";

/** One person in the channel header's row of members (a specimen). */
export interface MemberViewModel {
	readonly key: string;
	readonly name: string;
	readonly handle: string;
	readonly shape: "round" | "hexagon";
	readonly initials: string | null;
	readonly unit: string;
}

/** One thread of the specimens' list: its first line, who started it, how it went on. */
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

/** One state of the form in the workshop, with its caption. */
export interface FormSpecimen {
	readonly caption: string;
	readonly form: NewThreadFormViewModel;
}

export interface NewThreadSpecimens {
	readonly title: string;
	readonly description: string;
	readonly channel: ChannelSample;
	readonly emptyChannel: ChannelSample;
	readonly forms: Readonly<Record<FormState, FormSpecimen>>;
}

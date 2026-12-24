import { type TranslationKey, type TranslationParams, translate } from "@/core/i18n/translate";
import type { FormFieldViewModel } from "@/features/extensions";
import type { CommandFormViewModel, NewThreadFormViewModel } from "@/features/new-thread";
import { maxMessageLength } from "@/shared/lib/message-length";
import type {
	ChannelSample,
	FormSpecimen,
	FormState,
	MemberViewModel,
	NewThreadSpecimens,
	ThreadRowViewModel,
} from "../types/new-thread-specimens.types";

const t = (key: TranslationKey, params?: TranslationParams) => translate(key, params);

const members: readonly [string, MemberViewModel["shape"], string, string][] = [
	["anna", "round", "A", "1"],
	["bob", "round", "B", "5"],
	["carla", "round", "C", "3"],
	["dan", "round", "D", "6"],
	["annaAgent", "hexagon", "", "1"],
	["bobAgent", "hexagon", "", "5"],
	["carlaAgent", "hexagon", "", "3"],
];

function memberOf([id, shape, initials, unit]: (typeof members)[number]): MemberViewModel {
	const name = t(`newThread.sample.member.${id}` as TranslationKey);
	return {
		key: id,
		name,
		handle: `@${name
			.toLowerCase()
			.replace(/'s agent$/, "-agent")
			.replace(/\s+/g, "-")}`,
		shape,
		initials: initials === "" ? null : initials,
		unit,
	};
}

const rows: readonly {
	replies: number;
	author: "anna" | "bob" | "carla" | "annaAgent";
	time: string;
	unread: number;
	closed?: boolean;
}[] = [
	{ replies: 6, author: "anna", time: "12:40", unread: 2 },
	{ replies: 3, author: "annaAgent", time: "09:05", unread: 1 },
	{ replies: 11, author: "bob", time: "Mon", unread: 0 },
	{ replies: 4, author: "carla", time: "Dec 9", unread: 0 },
	{ replies: 8, author: "bob", time: "Dec 5", unread: 0, closed: true },
];

function threadRows(): readonly ThreadRowViewModel[] {
	return rows.map((row, index) => ({
		key: `thread-${index + 1}`,
		title: t(`newThread.sample.thread.${index + 1}` as TranslationKey),
		byline: t("newThread.sample.byline", {
			author: t(`newThread.sample.member.${row.author}` as TranslationKey),
			replies: t("threads.replies.other", { count: row.replies }),
			time: row.time,
		}),
		unreadCount: row.unread,
		unreadLabel: t("newThread.channel.unread", { count: row.unread }),
		stateLabel: row.closed ? t("newThread.sample.closed") : null,
	}));
}

function channel(threads: readonly ThreadRowViewModel[]): ChannelSample {
	const all = members.map(memberOf);
	const more = all.slice(4);
	return {
		name: t("newThread.sample.channel"),
		topic: t("newThread.sample.topic"),
		repo: t("newThread.sample.repo"),
		shown: all.slice(0, 4),
		more,
		moreText: `+${more.length}`,
		moreLabel: t("newThread.channel.membersMore", { count: more.length }),
		threads,
	};
}

/** The arguments of `/review`, as its argument form draws them: a pull request, typed, and a choice. */
function commandFields(): readonly FormFieldViewModel[] {
	return [
		{
			id: "pr",
			label: t("newThread.sample.arg.pr"),
			description: "",
			required: true,
			kind: "reference",
			value: "acme/web-app#812",
			options: [],
			references: [],
			referencesNote: t("newThread.command.reference.note"),
			error: "",
		},
		{
			id: "focus",
			label: t("newThread.sample.arg.focus"),
			description: "",
			required: false,
			kind: "choice",
			value: "tests",
			options: (["everything", "tests", "security"] as const).map((id) => ({
				value: id,
				label: t(`newThread.sample.focus.${id}` as TranslationKey),
			})),
			references: [],
			referencesNote: "",
			error: "",
		},
	];
}

function commandForm(): CommandFormViewModel {
	const commands = ["review", "standup", "gate"] as const;
	return {
		id: "hub/review",
		commands: commands.map((id) => ({
			value: `hub/${id}`,
			label: t(`newThread.sample.command.${id}` as TranslationKey),
		})),
		fields: commandFields(),
		line: t("newThread.sample.commandLine"),
	};
}

function form(key: FormState): FormSpecimen {
	const repo = t("newThread.sample.repo");
	const common = {
		mode: "message",
		title: "",
		titlePlaceholder: "",
		titleError: "",
		titleFocused: false,
		titleMax: 120,
		message: "",
		messageMax: maxMessageLength,
		messageError: "",
		repo,
		channelRepo: repo,
		repoError: "",
		askAgent: false,
		agentName: t("newThread.sample.agent"),
		command: null,
		refusal: "",
		sending: false,
	} as const satisfies NewThreadFormViewModel;
	const caption = t(`newThread.state.${key}`);
	switch (key) {
		case "empty":
			return { caption, form: { ...common, titleFocused: true } };
		case "filled":
			return {
				caption,
				form: {
					...common,
					title: t("newThread.sample.title"),
					message: t("newThread.sample.message"),
					repo: t("newThread.sample.otherRepo"),
					askAgent: true,
				},
			};
		case "command":
			return {
				caption,
				form: {
					...common,
					mode: "command",
					title: t("newThread.sample.commandTitle"),
					titlePlaceholder: t("newThread.sample.commandLine"),
					command: commandForm(),
				},
			};
		case "error":
			return {
				caption,
				form: {
					...common,
					message: t("newThread.sample.message"),
					titleError: t("newThread.field.title.error"),
				},
			};
	}
}

/** The workshop's specimens of the channel without a composer and the New thread form (#769): sample data only. */
export function newThreadSpecimens(): NewThreadSpecimens {
	return {
		title: t("newThread.specimens.title"),
		description: t("newThread.specimens.description"),
		channel: channel(threadRows()),
		emptyChannel: channel([]),
		forms: {
			empty: form("empty"),
			filled: form("filled"),
			command: form("command"),
			error: form("error"),
		},
	};
}

import { type TranslationKey, type TranslationParams, translate } from "@/core/i18n/translate";
import { type OverviewReference, referenceTag } from "@/features/references";
import type {
	ChannelSample,
	CommandFormViewModel,
	FormState,
	MemberViewModel,
	NewThreadFormViewModel,
	NewThreadSpecimens,
	PlaceViewModel,
	ReferencePickViewModel,
	ThreadRowViewModel,
} from "../types/new-thread.types";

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

const base: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 0,
	url: "",
	label: "",
	title: null,
	state: "open",
	source: null,
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: null,
	provider: "github",
	status: null,
	stateType: null,
	assignee: null,
	priority: null,
	ci: null,
};

function pick(number: 812 | 809, selected: boolean): ReferencePickViewModel {
	const ci = { state: "passed", done: 5, total: 5, failed: 0 } as const;
	const item: OverviewReference = {
		...base,
		number,
		url: `https://github.com/acme/web-app/pull/${number}`,
		label: `acme/web-app#${number}`,
		ci: number === 812 ? ci : null,
	};
	return {
		key: `pull-${number}`,
		tag: referenceTag(item),
		title: t(`newThread.sample.pull.${number}` as TranslationKey),
		selected,
	};
}

function commandForm(): CommandFormViewModel {
	const commands = ["review", "standup", "gate"] as const;
	return {
		id: "review",
		commands: commands.map((id) => ({
			value: id,
			label: t(`newThread.sample.command.${id}` as TranslationKey),
		})),
		picks: [pick(812, true), pick(809, false)],
		reference: "acme/web-app#812",
		focus: "tests",
		focusOptions: (["everything", "tests", "security"] as const).map((id) => ({
			value: id,
			label: t(`newThread.sample.focus.${id}` as TranslationKey),
		})),
		line: t("newThread.sample.commandLine"),
	};
}

function form(key: FormState): NewThreadFormViewModel {
	const repo = t("newThread.sample.repo");
	const common = {
		key,
		caption: t(`newThread.state.${key}`),
		mode: "message",
		title: "",
		titlePlaceholder: "",
		titleError: "",
		titleFocused: false,
		message: "",
		repo,
		channelRepo: repo,
		askAgent: false,
		agentName: t("newThread.sample.agent"),
		command: null,
	} as const satisfies NewThreadFormViewModel;
	switch (key) {
		case "empty":
			return { ...common, titleFocused: true };
		case "filled":
			return {
				...common,
				title: t("newThread.sample.title"),
				message: t("newThread.sample.message"),
				repo: t("newThread.sample.otherRepo"),
				askAgent: true,
			};
		case "command":
			return {
				...common,
				mode: "command",
				title: t("newThread.sample.commandTitle"),
				titlePlaceholder: t("newThread.sample.commandLine"),
				command: commandForm(),
			};
		case "error":
			return {
				...common,
				message: t("newThread.sample.message"),
				titleError: t("newThread.field.title.error"),
			};
	}
}

const placeKeys = [
	["dialog", "A"],
	["inline", "B"],
	["panel", "C"],
] as const;

function places(): readonly PlaceViewModel[] {
	return placeKeys.map(([key, letter]) => ({
		key,
		letter,
		heading: t("newThread.place.heading", {
			letter,
			name: t(`newThread.place.${key}` as TranslationKey),
		}),
		name: t(`newThread.place.${key}` as TranslationKey),
		description: t(`newThread.place.${key}.description` as TranslationKey),
		costs: (["focus", "phone", "keyboard"] as const).map((cost) => ({
			key: cost,
			label: t(`newThread.cost.${cost}`),
			text: t(`newThread.place.${key}.${cost}` as TranslationKey),
		})),
	}));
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
		places: places(),
	};
}

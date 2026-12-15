import { type TranslationKey, translate } from "@/core/i18n/translate";
import {
	emptyScheduleDraft,
	inSendOrder,
	type ScheduleDraft,
	type ScheduledListViewModel,
	type ScheduledMessage,
	type SchedulePickerViewModel,
	scheduledCountLabel,
	toDateInput,
	toScheduledRowViewModel,
	toSchedulePickerViewModel,
	toTimeInput,
} from "@/features/scheduled-messages";

/** The moment the specimens are drawn at: a Wednesday morning, so every quick choice (and Monday) is on offer. */
const NOW = new Date(2026, 11, 16, 10, 30).getTime();
const at = (day: number, hour: number, minute: number) =>
	new Date(2026, 11, day, hour, minute).toISOString();

const t = (key: TranslationKey) => translate(key);

function sampleMessages(): readonly ScheduledMessage[] {
	return [
		{
			id: "sch_1",
			target: {
				kind: "channel",
				spaceId: "spc_dev",
				threadId: "msg_1",
				where: t("scheduled.sample.where.dev"),
				threadTitle: t("scheduled.sample.thread.retry"),
			},
			body: t("scheduled.sample.body.restart"),
			sendAt: at(16, 15, 2),
			state: "pending",
		},
		{
			id: "sch_2",
			target: {
				kind: "channel",
				spaceId: "spc_design",
				threadId: null,
				where: t("scheduled.sample.where.design"),
				threadTitle: "",
			},
			body: t("scheduled.sample.body.standup"),
			sendAt: at(17, 9, 0),
			state: "pending",
		},
		{
			id: "sch_3",
			target: {
				kind: "direct",
				spaceId: "dm_bob",
				threadId: null,
				where: t("scheduled.sample.where.bob"),
				threadTitle: "",
			},
			body: t("scheduled.sample.body.check"),
			sendAt: at(21, 9, 0),
			state: "pending",
		},
	];
}

const create: ScheduleDraft = {
	...emptyScheduleDraft,
	open: true,
	where: t("scheduled.sample.where.dev"),
};

/** One picker, as `toSchedulePickerViewModel` draws a draft at the specimens' moment. */
function picker(change: Partial<ScheduleDraft>): SchedulePickerViewModel {
	return toSchedulePickerViewModel({ ...create, ...change }, NOW);
}

interface PickerSpecimen {
	readonly key: string;
	readonly caption: string;
	readonly picker: SchedulePickerViewModel;
}

interface ListSpecimen {
	readonly key: string;
	readonly caption: string;
	readonly list: ScheduledListViewModel;
}

export interface ScheduledSpecimens {
	readonly title: string;
	readonly description: string;
	readonly pickers: readonly PickerSpecimen[];
	readonly phone: SchedulePickerViewModel;
	readonly lists: readonly ListSpecimen[];
	/** The line under a composer: its words. */
	readonly line: { readonly label: string; readonly next: string; readonly link: string };
}

/** What the workshop draws for Send later (#309): sample data only, at a fixed moment. */
export function scheduledSpecimens(): ScheduledSpecimens {
	const messages = inSendOrder(sampleMessages());
	const rows = messages.map((message) => toScheduledRowViewModel(message, NOW));
	const first = messages[0];
	const firstAt = Date.parse(first?.sendAt ?? "");
	const list = (state: ScheduledListViewModel["state"]): ScheduledListViewModel => ({
		state,
		rows: state === "ready" ? rows : [],
		selectedId: state === "ready" ? (rows[0]?.id ?? null) : null,
		count: state === "ready" ? scheduledCountLabel(rows.length) : "",
	});
	return {
		title: t("scheduled.specimens.title"),
		description: t("scheduled.specimens.description"),
		pickers: [
			{ key: "empty", caption: t("scheduled.specimens.picker.empty"), picker: picker({}) },
			{
				key: "quick",
				caption: t("scheduled.specimens.picker.quick"),
				picker: picker({ choice: "tomorrow" }),
			},
			{
				key: "custom",
				caption: t("scheduled.specimens.picker.custom"),
				picker: picker({
					choice: "custom",
					date: toDateInput(new Date(2026, 11, 18, 14, 30).getTime()),
					time: toTimeInput(new Date(2026, 11, 18, 14, 30).getTime()),
				}),
			},
			{
				key: "error",
				caption: t("scheduled.specimens.picker.error"),
				picker: picker({ choice: "custom", date: "2026-12-16", time: "10:30", tried: true }),
			},
			{
				key: "edit",
				caption: t("scheduled.specimens.picker.edit"),
				picker: picker({
					mode: "edit",
					where: first?.target.where ?? "",
					body: first?.body ?? "",
					choice: "custom",
					date: toDateInput(firstAt),
					time: toTimeInput(firstAt),
				}),
			},
		],
		phone: picker({ choice: "inThreeHours" }),
		lists: [
			{ key: "ready", caption: t("scheduled.specimens.list.ready"), list: list("ready") },
			{ key: "empty", caption: t("scheduled.specimens.list.empty"), list: list("empty") },
			{ key: "loading", caption: t("scheduled.specimens.list.loading"), list: list("loading") },
			{ key: "failed", caption: t("scheduled.specimens.list.failed"), list: list("failed") },
		],
		line: {
			label: scheduledCountLabel(2),
			next: translate("scheduled.line.next", { when: rows[0]?.when ?? "" }),
			link: translate("scheduled.line.open"),
		},
	};
}

import { type TranslationKey, translate } from "@/core/i18n/translate";
import {
	type ScheduledListViewModel,
	type ScheduledPlace,
	toScheduledRowViewModel,
} from "@/features/scheduled-list";
import {
	emptyScheduleDraft,
	inSendOrder,
	type ScheduleDraft,
	type ScheduledMessage,
	type SchedulePickerViewModel,
	scheduledCountLabel,
	toDateInput,
	toSchedulePickerViewModel,
	toTimeInput,
} from "@/features/scheduled-messages";

/** The moment the specimens are drawn at: a Wednesday morning, so every quick choice (and Monday) is on offer. */
const NOW = new Date(2026, 11, 16, 10, 30).getTime();
const at = (day: number, hour: number, minute: number) =>
	new Date(2026, 11, day, hour, minute).toISOString();

const t = (key: TranslationKey) => translate(key);

const message = (
	id: string,
	spaceId: string,
	threadId: string | null,
	body: string,
	sendAt: string,
	overrides: Partial<ScheduledMessage> = {},
): ScheduledMessage => ({
	id,
	spaceId,
	threadId,
	body,
	sendAt,
	version: 1,
	state: "pending",
	failure: null,
	...overrides,
});

function sampleMessages(): readonly ScheduledMessage[] {
	return [
		message("sch_1", "spc_dev", "msg_1", t("scheduled.sample.body.restart"), at(16, 15, 2)),
		message("sch_2", "spc_design", null, t("scheduled.sample.body.standup"), at(17, 9, 0)),
		message("sch_3", "dm_bob", null, t("scheduled.sample.body.check"), at(21, 9, 0)),
		message("sch_4", "spc_dev", "msg_1", t("scheduled.sample.body.late"), at(15, 9, 0), {
			state: "failed",
			failure: { code: "schedule_overdue", message: "" },
		}),
	];
}

/** Where each sample goes, as the list names it. */
const samplePlaces: Readonly<Record<string, ScheduledPlace>> = {
	sch_1: {
		where: t("scheduled.sample.where.dev"),
		threadTitle: t("scheduled.sample.thread.retry"),
	},
	sch_2: { where: t("scheduled.sample.where.design"), threadTitle: "" },
	sch_3: { where: t("scheduled.sample.where.bob"), threadTitle: "" },
	sch_4: {
		where: t("scheduled.sample.where.dev"),
		threadTitle: t("scheduled.sample.thread.retry"),
	},
};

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
	const rows = messages.map((sample) =>
		toScheduledRowViewModel(sample, samplePlaces[sample.id] ?? { where: "", threadTitle: "" }, NOW),
	);
	const first = messages.find((sample) => sample.id === "sch_1");
	const firstAt = Date.parse(first?.sendAt ?? "");
	const list = (state: ScheduledListViewModel["state"]): ScheduledListViewModel => ({
		state,
		rows: state === "ready" ? rows : [],
		selectedId: state === "ready" ? "sch_1" : null,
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
					where: samplePlaces.sch_1?.where ?? "",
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
			next: translate("scheduled.line.next", {
				when: rows.find((row) => row.id === "sch_1")?.when ?? "",
			}),
			link: translate("scheduled.line.open"),
		},
	};
}

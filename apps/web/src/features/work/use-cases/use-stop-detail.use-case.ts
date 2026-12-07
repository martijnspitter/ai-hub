import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";

type DetailKey = "thread" | "channel" | "repo" | "state" | "status" | "note" | "swarm" | "brief";

const labels = {
	thread: "work.stopView.thread",
	channel: "work.stopView.channel",
	repo: "work.stopView.repo",
	state: "work.stopView.state",
	status: "work.stopView.status",
	note: "work.stopView.note",
	swarm: "work.stopView.swarm",
	brief: "work.stopView.brief",
} as const satisfies Record<DetailKey, Parameters<typeof translate>[0]>;

/** The detail pane of a stop view: the rows of `item.detail` it has, in the order given. */
export function useStopDetail(item: CommandViewItem, keys: readonly DetailKey[]) {
	const detail = item.detail ?? {};
	return {
		viewModel: {
			rows: keys
				.filter((key) => !!detail[key])
				.map((key) => ({ key, label: translate(labels[key]), value: detail[key] ?? "" })),
		},
	};
}

import type { CommandViewItem } from "@/core/actions/command-view";

/** The detail pane of the `thread.closeConfirm` view: what is still open (the questions, one per line). */
export function useCloseConfirmDetail(item: CommandViewItem) {
	const questions = (item.detail?.questions ?? "").split("\n").filter((line) => line !== "");
	return { viewModel: { message: item.detail?.message ?? "", questions } };
}

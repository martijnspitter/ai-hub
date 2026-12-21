import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { withThenOpen } from "@/core/commands/then-open";
import { ChangeDiffComparisonCommand } from "../commands/change-diff-comparison.command";
import { GetDiffComparisonCommand } from "../commands/get-diff-comparison.command";

/**
 * A diff on screen with an earlier version to compare with (#849) publishes `compareDiffId` in the context `diff`, and
 * `comparePickerOpen` while its picker is open. `diff.compareWith` opens the picker of those versions; `Esc` closes the
 * picker itself (the menu does), and `diff.close` leaves it alone while `comparePickerOpen` says it is open. `diff.compare` (a picker item, the retry of a refusal) asks the
 * hub for what changed since the version `from` and opens it in the same view (`threadId`, `threadPath`, `to`, `from`,
 * `surface`, and `mode` when the URL has one). The hub's refusal raises no notice: the view says it in place.
 */
export const diffComparisonActions = [
	defineAction({
		id: "diff.compareWith",
		group: "diff",
		label: "actions.diff.compareWith",
		where: "diff",
		keybinding: "shift+v",
		command: ({ data }) =>
			data.compareDiffId
				? ChangeDiffComparisonCommand({
						diffId: data.compareDiffId,
						change: { kind: "open", open: true },
					})
				: null,
	}),
	defineAction({
		id: "diff.compare",
		group: "diff",
		label: "actions.diff.compare",
		where: "diff",
		command: ({ data }) =>
			data.threadId && data.to && data.from
				? withThenOpen(
						withQuietFailure(
							GetDiffComparisonCommand({
								threadId: data.threadId,
								threadPath: data.threadPath ?? "",
								to: data.to,
								from: data.from,
								surface: data.surface === "page" ? "page" : "panel",
								mode: data.mode === "split" || data.mode === "unified" ? data.mode : undefined,
							}),
						),
					)
				: null,
	}),
];

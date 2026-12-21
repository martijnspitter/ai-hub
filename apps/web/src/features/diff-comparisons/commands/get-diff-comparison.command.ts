import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IDiffComparisonsAdapter } from "../adapters/diff-comparisons.adapter";
import type { GetDiffComparisonPayload } from "../types/diff-comparison.types";

/**
 * operationId `get_diff_comparison` (#849): "what changed since `from`", the change between two versions of a diff, from
 * the source (for a pull request, GitHub's compare of the two pushes' heads). Resolves to the comparison's artifact id;
 * nothing is stored here, the diff view reads the artifact and its content itself. The hub decides, and says why when it
 * can't: a version with no commit, history rewritten, no connection, GitHub unreachable. The result is opened by
 * `withThenOpen` (`diff-comparisons.feature.ts` says where).
 */
export const GetDiffComparisonCommand = defineCommand<GetDiffComparisonPayload, string>(
	"get_diff_comparison",
	"remote",
);

export function createGetDiffComparisonHandler(
	adapter: IDiffComparisonsAdapter,
): CommandHandler<ReturnType<typeof GetDiffComparisonCommand>> {
	return (command) =>
		adapter.getComparison(command.payload.to, command.payload.from, idempotencyKeyOf(command));
}

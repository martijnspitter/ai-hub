import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { toLinearIssueViewData } from "../services/linear-issue.mapper";

/** The rows of `references.createThread`: the Linear issue typed, to start a thread from in the open channel. */
export function useCreateThreadCommandView({ query }: CommandViewInput): CommandViewData {
	const { data } = useActionContextRepository();
	return toLinearIssueViewData(query, "create", data);
}

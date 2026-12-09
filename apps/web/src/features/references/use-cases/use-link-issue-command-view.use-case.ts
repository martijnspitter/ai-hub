import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { toLinearIssueViewData } from "../services/linear-issue.mapper";

/** The rows of the command centre's `references.linkIssue` view: the Linear issue typed, to link to the open thread. */
export function useLinkIssueCommandView({ query }: CommandViewInput): CommandViewData {
	const { data } = useActionContextRepository();
	return toLinearIssueViewData(query, "link", data);
}

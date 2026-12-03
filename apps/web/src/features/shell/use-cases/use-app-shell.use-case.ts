import { useParams } from "@tanstack/react-router";
import { useConnectionStatusRepository } from "@/core/repositories/use-connection-status.repository";
import { toConnectionViewModel, toNavLevelViewModels } from "../services/shell.mapper";

/**
 * The app's frame: the sidebar's navigation and the event stream's status. An open thread gets the page to itself:
 * no padding around it, and below `lg` the sidebar steps aside (#159).
 */
export function useAppShell() {
	const status = useConnectionStatusRepository();
	const { threadId } = useParams({ strict: false });
	return {
		viewModel: {
			threadOpen: threadId !== undefined,
			levels: toNavLevelViewModels(),
			connection: toConnectionViewModel(status),
		},
		handlers: {},
	};
}

import { useConnectionStatusRepository } from "@/core/repositories/use-connection-status.repository";
import { toConnectionViewModel, toNavLevelViewModels } from "../services/shell.mapper";

/** The app's frame: the sidebar's navigation and the event stream's status. */
export function useAppShell() {
	const status = useConnectionStatusRepository();
	return {
		viewModel: {
			levels: toNavLevelViewModels(),
			connection: toConnectionViewModel(status),
		},
		handlers: {},
	};
}

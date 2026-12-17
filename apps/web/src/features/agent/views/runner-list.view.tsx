import { MachineListView } from "@/features/machines";
import { RunnerCommandsView } from "@/features/onboarding";
import { useRunnerList } from "../use-cases/use-runner-list.use-case";

/** The machines your agent runs on, as the one machine row; with none, the commands that connect one. */
export function RunnerListView() {
	const { viewModel, handlers } = useRunnerList();
	return (
		<MachineListView
			status={viewModel.status}
			machines={viewModel.machines}
			keepAwakePending={viewModel.keepAwakePending}
			handlers={handlers}
			empty={<RunnerCommandsView />}
		/>
	);
}

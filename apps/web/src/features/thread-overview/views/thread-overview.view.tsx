import {
	type ThreadOverviewProps,
	useThreadOverview,
} from "../use-cases/use-thread-overview.use-case";
import { ThreadOverviewBodyView } from "./thread-overview-body.view";

/** Where the thread stands, for its side panel or sheet (#390): see `ThreadOverviewBodyView`. */
export function ThreadOverviewView(
	props: ThreadOverviewProps & { layout: "sections" | "segments" },
) {
	const { layout, ...rest } = props;
	const { viewModel, handlers } = useThreadOverview(rest);
	return <ThreadOverviewBodyView viewModel={viewModel} handlers={handlers} layout={layout} />;
}

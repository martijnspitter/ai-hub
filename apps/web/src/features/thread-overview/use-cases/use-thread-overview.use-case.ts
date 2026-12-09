import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { AgentServiceToken, useSessionTailRepository } from "@/features/agent";
import { useNow } from "@/shared/lib/use-now";
import {
	useActivityLimitRepository,
	useOverviewRevisionRepository,
	useThreadOverviewRepository,
} from "../repositories/use-thread-overview.repository";
import { toThreadOverviewViewModel } from "../services/thread-overview.mapper";
import { ThreadOverviewServiceToken } from "../services/thread-overview.service";
import { ACTIVITY_MAX, ACTIVITY_PAGE } from "../types/overview.types";

/** How often a queued agent's line is read against the clock; its minutes move slowly. */
const CLOCK_TICK_MS = 5000;

export interface ThreadOverviewProps {
	readonly threadId: string;
	/** The thread's title, for the Summary. */
	readonly title: string;
	/** The thread's own path: a jump to one of its messages is this path with `?message=`. */
	readonly threadPath: string;
	/** Ids of the messages I posted in the thread: they tell "your message is next" from someone else's. */
	readonly myMessageIds: ReadonlySet<string>;
	/** Where an action leaves to when the panel is a sheet over the thread (so the sheet closes); null beside it. */
	readonly dismissPath: string | null;
	readonly onHide?: (() => void) | undefined;
}

/**
 * What the thread panel shows (#390): `get_thread_overview` read when the panel opens, and again, after a short pause,
 * when an event that can change it arrives (`revision`). "Show more" raises the activity limit and reads again.
 * Jumping to a message, adding someone and folding a section are actions.
 */
export function useThreadOverview({
	threadId,
	title,
	threadPath,
	myMessageIds,
	dismissPath,
	onHide,
}: ThreadOverviewProps) {
	const service = useInjected(ThreadOverviewServiceToken);
	const agent = useInjected(AgentServiceToken);
	const tails = useSessionTailRepository();
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const overview = useThreadOverviewRepository(threadId);
	const activityLimit = useActivityLimitRepository(threadId);
	const revision = useOverviewRevisionRepository(threadId);
	const load = useLoadStatusRepository(scope, "overview");
	const { folded } = useUiPrefsRepository();
	const published = useActionContextRepository();

	// Read when the thread opens and when the person asks for more activity.
	useEffect(() => {
		void service.loadOverview(scope, threadId, activityLimit);
		// Your agent's sessions and runners tell which agent line may copy its terminal command, and where to run it (#413); read quietly.
		void agent.loadSessionTailTargetsQuietly();
	}, [service, agent, scope, threadId, activityLimit]);

	// An event that can change the overview: read again after a pause. Not before the first read has something to
	// replace (that read is already on its way).
	// biome-ignore lint/correctness/useExhaustiveDependencies: only a new event (revision) reads again
	useEffect(() => {
		if (revision > 0 && overview) {
			service.loadOverviewSoon(scope, threadId, activityLimit);
		}
	}, [revision]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const waiting = overview?.agents.some((agent) => agent.state === "queued") ?? false;
	const now = useNow(waiting, CLOCK_TICK_MS);

	const viewModel = toThreadOverviewViewModel(overview, {
		load,
		folded,
		activityLimit,
		myMessageIds,
		canAddSomeone: published.contexts.includes("composer"),
		now,
		threadId,
		title,
		tails,
	});

	return {
		viewModel,
		handlers: {
			onHide,
			onToggleFold: (section: string) =>
				void actions.runById("sidebar.toggleSection", contextOf({ section })),
			onShowMore: () =>
				void service.changeActivityLimit(
					threadId,
					Math.min(activityLimit + ACTIVITY_PAGE, ACTIVITY_MAX),
				),
			onRetry: () => void service.loadOverview(scope, threadId, activityLimit),
			onCopyTail: (sessionId: string, runnerName: string) =>
				void actions.runById("session.copyTailCommand", contextOf({ sessionId, runnerName })),
			onJump: (messageId: string) =>
				void actions.runById(
					"nav.open",
					contextOf({ path: `${threadPath}?message=${encodeURIComponent(messageId)}` }),
				),
			onAddSomeone: () => {
				void actions.runById("composer.mention", published);
				if (dismissPath) {
					void actions.runById("nav.open", contextOf({ path: dismissPath }));
				}
			},
		},
	};
}

import { useEffect, useId } from "react";
import type { CommandViewData } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useChannelsRepository, useThreadsRepository } from "@/features/channels";
import { toThreadTitle } from "@/features/chat";
import { paths } from "@/shared/lib/paths";
import {
	useWakeGrantsRepository,
	useWakeGrantsStaleRepository,
} from "../repositories/use-cockpit.repository";
import { toGrantsViewData } from "../services/agent.mapper";
import { AgentServiceToken } from "../services/agent.service";

/**
 * The items of the command centre's `agent.grants` view (#450): your active thread grants. The grants are listed once
 * when the view opens and the store is empty (events keep them current after that; a new grant is read again), and
 * the titles come from the threads the app already knows.
 */
export function useGrantsCommandView(): CommandViewData {
	const service = useInjected(AgentServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const grants = useWakeGrantsRepository();
	const stale = useWakeGrantsStaleRepository();
	const threads = useThreadsRepository();
	const channels = useChannelsRepository();
	const load = useRequestStatusRepository(scope, "grants");

	// biome-ignore lint/correctness/useExhaustiveDependencies: read when empty, or when a grant was made since
	useEffect(() => {
		if (grants === null || stale) {
			void scopes.track(scope, "grants", () => service.loadGrants());
		}
	}, [scopes, scope, service, grants === null, stale]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const wanted = new Set(Object.values(grants ?? {}).map((grant) => grant.threadId));
	const titles = Object.fromEntries(
		threads
			.filter((thread) => wanted.has(thread.id))
			.map((thread) => [thread.id, toThreadTitle(thread.root)]),
	);
	const threadPaths = Object.fromEntries(
		threads.flatMap((thread) => {
			const channel = wanted.has(thread.id)
				? channels.find((candidate) => candidate.id === thread.channelId)
				: undefined;
			return channel ? [[thread.id, paths.channelThread(channel.name, thread.id)]] : [];
		}),
	);
	return toGrantsViewData({
		grants: grants ? Object.values(grants) : null,
		titles,
		threadPaths,
		now: Date.now(),
		state: load === "failed" ? "failed" : "ready",
	});
}

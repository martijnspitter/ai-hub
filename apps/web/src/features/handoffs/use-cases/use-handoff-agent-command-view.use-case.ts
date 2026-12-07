import { useEffect, useId } from "react";
import type { CommandViewData } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useHandoffAgentsRepository,
	useHandoffMeRepository,
} from "../repositories/use-handoffs.repository";
import { toHandoffAgentViewData } from "../services/handoffs.mapper";
import { HandoffsServiceToken } from "../services/handoffs.service";

/**
 * The items of the command centre's `handoff.agent` view (#449): the agents of other people, read when the view opens
 * (`list_agents`); the command centre filters them over name and expertise as you type. The thread to hand off is the
 * one open behind the command centre (its published `threadId`). Leaving the view ends the scope.
 */
export function useHandoffAgentCommandView(): CommandViewData {
	const service = useInjected(HandoffsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const agents = useHandoffAgentsRepository();
	const me = useHandoffMeRepository();
	const { data } = useActionContextRepository();
	const status = useRequestStatusRepository(scope, "agents");

	useEffect(() => {
		void scopes.track(scope, "agents", () => service.loadAgents());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	return toHandoffAgentViewData({
		agents,
		me,
		threadId: data.threadId ?? "",
		state: status === "failed" ? "failed" : status === "done" ? "ready" : "loading",
	});
}

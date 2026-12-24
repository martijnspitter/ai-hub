import { useEffect, useId } from "react";
import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { usePeopleRepository } from "@/features/composer";
import { useChatMeRepository, useConversationsRepository } from "@/features/direct-conversations";
import { toDirectViewData } from "../services/direct-view.mapper";
import { SpacesServiceToken } from "../services/spaces.service";

/**
 * The items of the command centre's "New conversation" view (#447): everyone you can talk to, read when the view opens;
 * the command centre filters them as you type, the accessory narrows them to people or agents. Leaving the view ends
 * the scope.
 */
export function useDirectCommandView({ accessory }: CommandViewInput): CommandViewData {
	const service = useInjected(SpacesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const me = useChatMeRepository();
	const people = usePeopleRepository();
	const { conversations, actors, self } = useConversationsRepository();
	const status = useRequestStatusRepository(scope, "people");

	useEffect(() => {
		void scopes.track(scope, "people", () => service.loadPeople());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	return toDirectViewData({
		people,
		me,
		conversations,
		actors,
		selfId: self?.id ?? null,
		where: accessory,
		state: status === "failed" ? "failed" : status === "done" ? "ready" : "loading",
	});
}

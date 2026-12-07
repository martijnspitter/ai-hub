import { useEffect, useId } from "react";
import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { toServerDemoData } from "../services/workshop-demo.mapper";
import { WorkshopDemoServiceToken } from "../services/workshop-demo.service";

/** The workshop's command view with server-side items: a fake server that answers after a delay, debounced and cancellable. */
export function useWorkshopServerView({ query, accessory }: CommandViewInput): CommandViewData {
	const service = useInjected(WorkshopDemoServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const status = useRequestStatusRepository(scope, "demo");

	useEffect(() => {
		service.loadItemsSoon(scope, query);
		return () => service.loadItemsSoon(scope, "");
	}, [service, scope, query]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return toServerDemoData(query, status, accessory);
}

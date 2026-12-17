import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useServerInfoRepository } from "../repositories/use-server-info.repository";
import { type ServerInfoViewModel, toServerInfoViewModel } from "../services/server-info.mapper";
import { ServerInfoServiceToken } from "../services/server-info.service";

type ServerInfoState =
	| { readonly status: "loading" | "failed" }
	| ({ readonly status: "ready" } & ServerInfoViewModel);

/** Shows which hub the app talks to (Settings → Hub → About). `useVersionNotice` keeps it current. */
export function useServerInfo() {
	const service = useInjected(ServerInfoServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const info = useServerInfoRepository();
	const load = useLoadStatusRepository(scope, "info");

	useEffect(() => {
		void scopes.track(scope, "info", () => service.load());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	let viewModel: ServerInfoState;
	if (info) {
		viewModel = { status: "ready", ...toServerInfoViewModel(info) };
	} else {
		viewModel = { status: load === "failed" ? "failed" : "loading" };
	}

	return { viewModel };
}

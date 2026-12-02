import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useServerInfoRepository } from "../repositories/use-server-info.repository";
import { ServerInfoServiceToken } from "../services/server-info.service";

export type ServerInfoViewModel =
	| { readonly status: "loading" | "failed" }
	| {
			readonly status: "ready";
			readonly version: string;
			readonly apiVersion: string;
			readonly devMode: boolean;
	  };

/** Shows which hub the app talks to: loads `get_server_info` once and on demand. */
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

	let viewModel: ServerInfoViewModel;
	if (info) {
		viewModel = {
			status: "ready",
			version: translate("serverInfo.version", { version: info.version }),
			apiVersion: translate("serverInfo.apiVersion", { version: info.api_version }),
			devMode: info.dev,
		};
	} else {
		viewModel = { status: load === "failed" ? "failed" : "loading" };
	}

	return {
		viewModel,
		handlers: { onRefresh: () => void scopes.track(scope, "info", () => service.load()) },
	};
}

import { useCallback, useEffect, useState } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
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
	const info = useServerInfoRepository();
	const [failed, setFailed] = useState(false);

	const load = useCallback(async () => {
		const result = await service.load();
		setFailed(!result.ok);
	}, [service]);

	useEffect(() => {
		void load();
	}, [load]);

	let viewModel: ServerInfoViewModel;
	if (info) {
		viewModel = {
			status: "ready",
			version: translate("serverInfo.version", { version: info.version }),
			apiVersion: translate("serverInfo.apiVersion", { version: info.api_version }),
			devMode: info.dev,
		};
	} else {
		viewModel = { status: failed ? "failed" : "loading" };
	}

	return { viewModel, handlers: { onRefresh: load } };
}

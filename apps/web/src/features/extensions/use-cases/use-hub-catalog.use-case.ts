import { useEffect, useId, useMemo } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useCatalogLoadedRepository,
	useCatalogRepository,
	useCatalogStaleRepository,
} from "../repositories/use-extensions.repository";
import { ExtensionsServiceToken } from "../services/extensions.service";

/**
 * The hub's own commands as every member has them (#738): the `source: hub` part of `list_commands`, the default set and
 * what admins offered, without the commands an admin turned off. Settings → Hub → Commands lists them for a member, read
 * only. Read when shown (with its own status, so the page can say it failed), and again when an admin changes them.
 */
export function useHubCatalog() {
	const service = useInjected(ExtensionsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const commands = useCatalogRepository();
	const loaded = useCatalogLoadedRepository();
	const stale = useCatalogStaleRepository();
	const load = useLoadStatusRepository(scope, "catalog");
	const read = () => void scopes.track(scope, "catalog", () => service.loadCommands());

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	useEffect(() => {
		if (!loaded || stale) {
			void scopes.track(scope, "catalog", () => service.loadCommands());
		}
	}, [scopes, scope, service, loaded, stale]);

	const hub = useMemo(() => commands.filter((c) => c.source === "hub"), [commands]);
	return {
		viewModel: { status: loaded ? ("ready" as const) : load, commands: hub },
		handlers: { onRetry: read },
	};
}

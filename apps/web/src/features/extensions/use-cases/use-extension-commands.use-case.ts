import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import {
	useCatalogLoadedRepository,
	useCatalogRepository,
	useCatalogStaleRepository,
} from "../repositories/use-extensions.repository";
import { ExtensionsServiceToken } from "../services/extensions.service";

/**
 * The commands you can run, the hub's and your linked extensions' (#668): read once, when a view that offers them (the
 * command centre, the composer) is first shown, and kept by `extension.registered` and `extension.unlinked` after that.
 * When an admin changes the hub's commands (#738), the views on screen read them again.
 */
export function useExtensionCommands() {
	const service = useInjected(ExtensionsServiceToken);
	const commands = useCatalogRepository();
	const loaded = useCatalogLoadedRepository();
	const stale = useCatalogStaleRepository();
	useEffect(() => {
		if (!loaded || stale) {
			void service.loadCommands();
		}
	}, [service, loaded, stale]);
	return { viewModel: { commands }, handlers: {} };
}

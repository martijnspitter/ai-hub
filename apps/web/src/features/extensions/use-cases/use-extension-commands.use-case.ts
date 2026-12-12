import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import {
	useCatalogLoadedRepository,
	useCatalogRepository,
} from "../repositories/use-extensions.repository";
import { ExtensionsServiceToken } from "../services/extensions.service";

/**
 * Your linked extensions' commands (#668): read once, when a view that offers them (the command centre, the composer) is
 * first shown, and kept by `extension.registered` and `extension.unlinked` after that.
 */
export function useExtensionCommands() {
	const service = useInjected(ExtensionsServiceToken);
	const commands = useCatalogRepository();
	const loaded = useCatalogLoadedRepository();
	useEffect(() => {
		if (!loaded) {
			void service.loadCommands();
		}
	}, [service, loaded]);
	return { viewModel: { commands }, handlers: {} };
}

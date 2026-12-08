// The navigation adapter (#220): the one place besides app/router.tsx that touches the router's navigation. It tells
// every `CommandLink` which path the app shows and what "open" means: running the `nav.open` action, so a click
// goes through the command bus like a keybinding or the command centre does. Likewise a code block's copy button
// runs the `code.copy` action.
import { useRouterState } from "@tanstack/react-router";
import { type ReactNode, useCallback, useMemo } from "react";
import { CodeCopyContextProvider } from "@/shared/ui/code-block";
import { NavigationContextProvider } from "@/shared/ui/command-link";
import { LinkOpenContextProvider } from "@/shared/ui/reference-link";
import { VisualizationHostProvider } from "@/shared/ui/visualization";
import { useInjected } from "../di/use-injected";
import { ActionServiceToken } from "../services/action.service";

export function NavigationProvider({ children }: { children: ReactNode }) {
	const actions = useInjected(ActionServiceToken);
	const currentPath = useRouterState({ select: (state) => state.location.pathname });
	const navigation = useMemo(
		() => ({
			currentPath,
			open: (path: string) => void actions.runById("nav.open", { contexts: [], data: { path } }),
		}),
		[actions, currentPath],
	);
	return <NavigationContextProvider navigation={navigation}>{children}</NavigationContextProvider>;
}

export function CodeCopyProvider({ children }: { children: ReactNode }) {
	const actions = useInjected(ActionServiceToken);
	const copy = useCallback(
		async (text: string) => {
			const result = await actions.runById("code.copy", { contexts: [], data: { text } });
			return result?.ok === true && result.value === true;
		},
		[actions],
	);
	return <CodeCopyContextProvider copy={copy}>{children}</CodeCopyContextProvider>;
}

/** A mentioned pull request or issue opens through the `link.open` action, in a new tab. */
export function LinkOpenProvider({ children }: { children: ReactNode }) {
	const actions = useInjected(ActionServiceToken);
	const open = useCallback(
		(url: string) => void actions.runById("link.open", { contexts: [], data: { url } }),
		[actions],
	);
	return <LinkOpenContextProvider open={open}>{children}</LinkOpenContextProvider>;
}

/**
 * A diagram or chart's expand button runs `visualization.expand`; the block under the pointer or focus is the context
 * `shift+f` applies to (`visualization`), published here because a block is shared UI that knows no actions.
 */
export function VisualizationProvider({ children }: { children: ReactNode }) {
	const actions = useInjected(ActionServiceToken);
	const host = useMemo(
		() => ({
			expand: (kind: string, source: string) =>
				void actions.runById("visualization.expand", { contexts: [], data: { kind, source } }),
			select: (selection: { kind: string; source: string } | null) =>
				void actions.publish(
					"visualization-block",
					selection ? ["visualization"] : [],
					selection ? { kind: selection.kind, source: selection.source } : {},
				),
		}),
		[actions],
	);
	return <VisualizationHostProvider host={host}>{children}</VisualizationHostProvider>;
}

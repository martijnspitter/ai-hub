import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { toViewerActionData } from "../services/design-viewer.mapper";
import type {
	DesignViewerHandlers,
	DesignViewerViewModel,
	DesignWidth,
} from "../types/design.types";

/** The action of each width preset: one per key. */
const widthActions: Readonly<Record<DesignWidth, string>> = {
	phone: "design.widthPhone",
	tablet: "design.widthTablet",
	desktop: "design.widthDesktop",
};

/**
 * The keys of a full-size view (#786): tells the action system the view is on screen (the place "This design", and the
 * context `design-viewer` with the links its keys lead to), and gives the controls the actions they run.
 */
export function useDesignViewerKeys(
	scope: string,
	artifactId: string,
	viewModel: DesignViewerViewModel,
): DesignViewerHandlers {
	const actions = useInjected(ActionServiceToken);
	usePlace("design", { artifactId });
	const data = toViewerActionData(viewModel, scope);
	const dataKey = JSON.stringify(data);
	// biome-ignore lint/correctness/useExhaustiveDependencies: `dataKey` stands for `data`
	useEffect(() => {
		void actions.publish(scope, ["design-viewer"], data);
	}, [actions, scope, dataKey]);
	return {
		onWidth: (width) => void actions.runById(widthActions[width], contextOf({ scope })),
		onToggleCompare: () => void actions.runById("design.compare", contextOf(data)),
	};
}

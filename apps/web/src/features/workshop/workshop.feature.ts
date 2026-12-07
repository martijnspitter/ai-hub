import { defineCommandView } from "@/core/actions/command-view";
import type { Container } from "@/core/di/container";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { WorkshopDemoService, WorkshopDemoServiceToken } from "./services/workshop-demo.service";
import { useWorkshopLocalView } from "./use-cases/use-workshop-local-view.use-case";
import { useWorkshopServerView } from "./use-cases/use-workshop-server-view.use-case";
import { WorkshopDemoDetailView } from "./views/workshop-demo-detail.view";

// The workshop is a page: the router mounts it only in the dev server and in the e2e build (VITE_WORKSHOP=1), see
// `app/router.tsx`. Its command-view demos are registered the same way (`app/bootstrap.ts`).
export const workshopPath = "/workshop";

/** The drill-down demos (#403): a view with local items and a detail pane, and one with delayed server items. */
export const workshopCommandViews = [
	defineCommandView({
		id: "workshop.local",
		title: "workshop.commandView.localTitle",
		placeholder: "workshop.commandView.placeholder",
		source: "local",
		Detail: WorkshopDemoDetailView,
		states: {
			empty: "workshop.commandView.empty",
			loading: "workshop.commandView.loading",
			failed: "workshop.commandView.failed",
		},
		useItems: useWorkshopLocalView,
	}),
	defineCommandView({
		id: "workshop.server",
		title: "workshop.commandView.serverTitle",
		placeholder: "workshop.commandView.placeholder",
		source: "remote",
		accessory: { label: "workshop.commandView.accessory", defaultOption: "all" },
		Detail: WorkshopDemoDetailView,
		states: {
			idle: {
				title: "workshop.commandView.idle",
				help: ["workshop.commandView.help"],
			},
			empty: "workshop.commandView.empty",
			loading: "workshop.commandView.loading",
			failed: "workshop.commandView.failed",
		},
		useItems: useWorkshopServerView,
	}),
];

export function registerWorkshopFeature(container: Container): void {
	container.register(
		WorkshopDemoServiceToken,
		(c) => new WorkshopDemoService(c.resolve(ViewScopeServiceToken)),
	);
}

import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ChangeDesignViewerCommand } from "../commands/change-design-viewer.command";

/**
 * The full-size view of a design (#786) publishes the context `design-viewer` with its `scope`, `threadHref`,
 * `previousVariantHref` / `nextVariantHref`, `olderVersionHref` / `newerVersionHref` (empty at either end), `canCompare`
 * and `comparing` (`"true"` / `"false"`). Every key of the view is one of these.
 */
export const designActions = [
	defineAction({
		id: "design.widthPhone",
		group: "designs",
		label: "actions.design.widthPhone",
		where: "design-viewer",
		keybinding: "1",
		command: ({ data }) =>
			data.scope
				? ChangeDesignViewerCommand({ scope: data.scope, change: { width: "phone" } })
				: null,
	}),
	defineAction({
		id: "design.widthTablet",
		group: "designs",
		label: "actions.design.widthTablet",
		where: "design-viewer",
		keybinding: "2",
		command: ({ data }) =>
			data.scope
				? ChangeDesignViewerCommand({ scope: data.scope, change: { width: "tablet" } })
				: null,
	}),
	defineAction({
		id: "design.widthDesktop",
		group: "designs",
		label: "actions.design.widthDesktop",
		where: "design-viewer",
		keybinding: "3",
		command: ({ data }) =>
			data.scope
				? ChangeDesignViewerCommand({ scope: data.scope, change: { width: "desktop" } })
				: null,
	}),
	defineAction({
		id: "design.compare",
		group: "designs",
		label: "actions.design.compare",
		where: "design-viewer",
		keybinding: "v",
		command: ({ data }) =>
			data.scope && data.canCompare === "true"
				? ChangeDesignViewerCommand({
						scope: data.scope,
						change: { compare: data.comparing !== "true" },
					})
				: null,
	}),
	defineAction({
		id: "design.previousVariant",
		group: "designs",
		label: "actions.design.previousVariant",
		where: "design-viewer",
		keybinding: "[",
		command: ({ data }) =>
			data.previousVariantHref ? NavigateCommand({ path: data.previousVariantHref }) : null,
	}),
	defineAction({
		id: "design.nextVariant",
		group: "designs",
		label: "actions.design.nextVariant",
		where: "design-viewer",
		keybinding: "]",
		command: ({ data }) =>
			data.nextVariantHref ? NavigateCommand({ path: data.nextVariantHref }) : null,
	}),
	defineAction({
		id: "design.olderVersion",
		group: "designs",
		label: "actions.design.olderVersion",
		where: "design-viewer",
		keybinding: ",",
		command: ({ data }) =>
			data.olderVersionHref ? NavigateCommand({ path: data.olderVersionHref }) : null,
	}),
	defineAction({
		id: "design.newerVersion",
		group: "designs",
		label: "actions.design.newerVersion",
		where: "design-viewer",
		keybinding: ".",
		command: ({ data }) =>
			data.newerVersionHref ? NavigateCommand({ path: data.newerVersionHref }) : null,
	}),
	defineAction({
		id: "design.back",
		group: "designs",
		label: "actions.design.back",
		where: "design-viewer",
		keybinding: "b",
		command: ({ data }) => (data.threadHref ? NavigateCommand({ path: data.threadHref }) : null),
	}),
];

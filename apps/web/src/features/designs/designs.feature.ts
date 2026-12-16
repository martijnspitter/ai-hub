import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { designActions } from "./actions/design.action";
import { DesignsAdapterToken } from "./adapters/designs.adapter";
import { createInMemoryDesignsAdapter } from "./adapters/in-memory-designs.adapter";
import {
	ChangeDesignViewerCommand,
	changeDesignViewerHandler,
} from "./commands/change-design-viewer.command";
import { GetArtifactCommand } from "./commands/get-artifact.command";
import { DesignsService, DesignsServiceToken } from "./services/designs.service";
import { designViewersReducer } from "./store/design-viewers.slice";
import { designsReducer } from "./store/designs.slice";

function registerDesignsFeature(container: Container, bus: CommandBus): void {
	// The stand-in until the hub's artifact API is wired (#786): the wiring brief registers the real adapter here.
	container
		.register(DesignsAdapterToken, () => createInMemoryDesignsAdapter())
		.register(DesignsServiceToken, (c) => new DesignsService(c.resolve(CommandBusToken)));
	bus
		.register(
			GetArtifactCommand,
			GetArtifactCommand.handler(container.resolve(DesignsAdapterToken)),
		)
		.register(ChangeDesignViewerCommand, changeDesignViewerHandler);
}

/**
 * Designs (#786, ADR-0039): the `design@1` card's live previews and the full-size view of a design, drawn only in a
 * sandboxed frame (`shared/ui/sandboxed-frame.tsx`). Offered only in the dev server and the e2e build until the hub's
 * artifact API is wired; the artifacts come from an in-memory stand-in.
 */
export const designsFeature = defineFeature({
	name: "designs",
	reducers: { designs: designsReducer, designViewers: designViewersReducer },
	actions: [...designActions],
	register: ({ container, bus }) => registerDesignsFeature(container, bus),
});

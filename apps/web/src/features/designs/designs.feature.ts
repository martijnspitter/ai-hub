import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { designActions } from "./actions/design.action";
import { createDesignsAdapter, DesignsAdapterToken } from "./adapters/designs.adapter";
import {
	ChangeDesignViewerCommand,
	changeDesignViewerHandler,
} from "./commands/change-design-viewer.command";
import { GetArtifactCommand } from "./commands/get-artifact.command";
import {
	RecordArtifactFailureCommand,
	recordArtifactFailureHandler,
} from "./commands/record-artifact-failure.command";
import { DesignsService, DesignsServiceToken } from "./services/designs.service";
import { designViewersReducer } from "./store/design-viewers.slice";
import { designsReducer } from "./store/designs.slice";
import { designsEventTypes } from "./store/designs-events";

function registerDesignsFeature(container: Container, bus: CommandBus): void {
	container
		.register(DesignsAdapterToken, (c) => createDesignsAdapter(c.resolve(HubApiClientToken)))
		.register(DesignsServiceToken, (c) => new DesignsService(c.resolve(CommandBusToken)));
	bus
		.register(
			GetArtifactCommand,
			GetArtifactCommand.handler(container.resolve(DesignsAdapterToken)),
		)
		.register(ChangeDesignViewerCommand, changeDesignViewerHandler)
		.register(RecordArtifactFailureCommand, recordArtifactFailureHandler);
}

/**
 * Designs (#786, ADR-0039): the `design@1` card's live previews and the full-size view of a design, drawn only in a
 * sandboxed frame (`shared/ui/sandboxed-frame.tsx`). Artifacts are read from the hub (`get_artifact`); their content is
 * only ever the `src` of that frame (`get_artifact_content`). `artifact.withdrawn` and `artifact.posted` keep what was
 * read up to date.
 */
export const designsFeature = defineFeature({
	name: "designs",
	reducers: { designs: designsReducer, designViewers: designViewersReducer },
	eventTypes: designsEventTypes,
	actions: [...designActions],
	register: ({ container, bus }) => registerDesignsFeature(container, bus),
});

import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { DesignsServiceToken } from "@/features/designs";
import { diffActions } from "./actions/diff.action";
import { createDiffsAdapter, DiffsAdapterToken } from "./adapters/diffs.adapter";
import { ChangeDiffViewCommand, changeDiffViewHandler } from "./commands/change-diff-view.command";
import { GetArtifactContentCommand } from "./commands/get-artifact-content.command";
import {
	RecordDiffFailureCommand,
	recordDiffFailureHandler,
} from "./commands/record-diff-failure.command";
import { DiffsService, DiffsServiceToken } from "./services/diffs.service";
import { diffViewsReducer } from "./store/diff-views.slice";
import { diffsReducer } from "./store/diffs.slice";

function registerDiffsFeature(container: Container, bus: CommandBus): void {
	container
		.register(DiffsAdapterToken, (c) => createDiffsAdapter(c.resolve(HubApiClientToken)))
		.register(
			DiffsServiceToken,
			(c) => new DiffsService(c.resolve(CommandBusToken), c.resolve(DesignsServiceToken)),
		);
	bus
		.register(
			GetArtifactContentCommand,
			GetArtifactContentCommand.handler(container.resolve(DiffsAdapterToken)),
		)
		.register(ChangeDiffViewCommand, changeDiffViewHandler)
		.register(RecordDiffFailureCommand, recordDiffFailureHandler);
}

/**
 * The diff view (#443, ADR-0036): a diff is an artifact of kind `diff`, read-only here: the `diff@1` card, the panel
 * beside a thread (`?panel=diff:<id>`) and the full width page (`/threads/$threadId/diff/$diffId`), one view over file
 * tree and stream. The content is read here (`get_artifact_content`); the artifact around it (`get_artifact`, its chain
 * of versions kept current by `artifact.posted`) is the designs feature's, for every kind.
 */
export const diffsFeature = defineFeature({
	name: "diffs",
	reducers: { diffs: diffsReducer, diffViews: diffViewsReducer },
	actions: [...diffActions],
	register: ({ container, bus }) => registerDiffsFeature(container, bus),
});

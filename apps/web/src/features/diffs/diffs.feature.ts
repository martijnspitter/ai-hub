import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { diffActions } from "./actions/diff.action";
import { diffsAvailable } from "./adapters/availability.adapter";
import { DiffsAdapterToken } from "./adapters/diffs.adapter";
import { ChangeDiffViewCommand, changeDiffViewHandler } from "./commands/change-diff-view.command";
import { GetDiffCommand } from "./commands/get-diff.command";
import {
	RecordDiffFailureCommand,
	recordDiffFailureHandler,
} from "./commands/record-diff-failure.command";
import { DiffsService, DiffsServiceToken } from "./services/diffs.service";
import { diffViewsReducer } from "./store/diff-views.slice";
import { diffsReducer } from "./store/diffs.slice";

function registerDiffsFeature(container: Container, bus: CommandBus): void {
	// The adapter is the stand-in's until the hub's API for diff artifacts is wired (`diffs-standin`, registered before).
	container.register(DiffsServiceToken, (c) => new DiffsService(c.resolve(CommandBusToken)));
	bus
		.register(GetDiffCommand, GetDiffCommand.handler(container.resolve(DiffsAdapterToken)))
		.register(ChangeDiffViewCommand, changeDiffViewHandler)
		.register(RecordDiffFailureCommand, recordDiffFailureHandler);
}

/**
 * The diff view (#443, ADR-0036): a diff is an artifact of kind `diff`, read-only here: the `diff@1` card, the panel
 * beside a thread (`?panel=diff:<id>`) and the full width page (`/threads/$threadId/diff/$diffId`), one view over file
 * tree and stream. The web part that needs no API: reads come from an in-memory adapter and everything is offered only
 * where `diffsAvailable`, until the hub's artifact API for kind `diff` is wired.
 */
export const diffsFeature = defineFeature({
	name: "diffs",
	reducers: { diffs: diffsReducer, diffViews: diffViewsReducer },
	actions: diffsAvailable ? [...diffActions] : [],
	register: ({ container, bus }) => registerDiffsFeature(container, bus),
});

import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { anchoredCommentActions } from "./actions/anchored-comments.action";
import {
	AnchoredCommentsAdapterToken,
	createAnchoredCommentsAdapter,
} from "./adapters/anchored-comments.adapter";
import {
	AskAgentAboutCommand,
	createAskAgentAboutHandler,
} from "./commands/ask-agent-about.command";
import {
	ChangeDiffCommentCommand,
	changeDiffCommentHandler,
} from "./commands/change-diff-comment.command";
import {
	AnchoredCommentsService,
	AnchoredCommentsServiceToken,
} from "./services/anchored-comments.service";
import { askSettlers } from "./store/ask-settlers";
import { diffCommentsReducer } from "./store/diff-comments.slice";

function registerAnchoredComments(container: Container, bus: CommandBus): void {
	container
		.register(AnchoredCommentsAdapterToken, (c) =>
			createAnchoredCommentsAdapter(c.resolve(HubApiClientToken)),
		)
		.register(
			AnchoredCommentsServiceToken,
			(c) => new AnchoredCommentsService(c.resolve(CommandBusToken)),
		);
	// A question asked from a search result opens the thread it was posted in (`threadPath`, from the hit).
	container
		.resolve(ThenOpenRegistryToken)
		.register(AskAgentAboutCommand, (payload) => payload.threadPath ?? null);
	bus
		.register(
			AskAgentAboutCommand,
			createAskAgentAboutHandler(container.resolve(AnchoredCommentsAdapterToken)),
		)
		.register(ChangeDiffCommentCommand, changeDiffCommentHandler);
}

/**
 * Anchored comments (#444, docs/design/diff-view.md §6): a comment on a line, a range or a hunk of a diff, and "Ask my
 * agent about this" (`ask_agent_about`, one command for a diff line, a message and a search result). It owns what a
 * person picked and wrote in a diff, the box and the inline threads the diff view draws under a line, and the quote an
 * anchored message shows in its thread. The messages themselves are the channels feature's.
 */
export const anchoredCommentsFeature = defineFeature({
	name: "anchored-comments",
	reducers: { diffComments: diffCommentsReducer },
	actions: [...anchoredCommentActions],
	settlers: askSettlers,
	register: ({ container, bus }) => registerAnchoredComments(container, bus),
});

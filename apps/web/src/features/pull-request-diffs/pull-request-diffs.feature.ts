import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { pullRequestDiffActions } from "./actions/pull-request-diff.action";
import {
	createPullRequestDiffsAdapter,
	PullRequestDiffsAdapterToken,
} from "./adapters/pull-request-diffs.adapter";
import {
	createGetPullRequestDiffHandler,
	GetPullRequestDiffCommand,
} from "./commands/get-pull-request-diff.command";
import { pullRequestDiffHref } from "./services/pull-request-diff-href.mapper";

function registerPullRequestDiffs(container: Container, bus: CommandBus): void {
	container.register(PullRequestDiffsAdapterToken, (c) =>
		createPullRequestDiffsAdapter(c.resolve(HubApiClientToken)),
	);
	bus.register(
		GetPullRequestDiffCommand,
		createGetPullRequestDiffHandler(container.resolve(PullRequestDiffsAdapterToken)),
	);
	container
		.resolve(ThenOpenRegistryToken)
		.register(GetPullRequestDiffCommand, (payload, diffId) => pullRequestDiffHref(payload, diffId));
}

/**
 * "View diff" on a pull request's tag (#445, docs/design/diff-view.md §3, source B): the diff of a pull request the
 * thread references, read by the hub from the org's GitHub connection (`get_pull_request_diff`) and opened in the diff
 * view (the diffs feature). The thread's tags offer it (`PullRequestDiffHostView`), `⌘K` too.
 */
export const pullRequestDiffsFeature = defineFeature({
	name: "pull-request-diffs",
	actions: [...pullRequestDiffActions],
	register: ({ container, bus }) => registerPullRequestDiffs(container, bus),
});

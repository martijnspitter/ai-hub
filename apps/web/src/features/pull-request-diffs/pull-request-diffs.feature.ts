import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { commitDiffActions } from "./actions/commit-diff.action";
import { pullRequestDiffActions } from "./actions/pull-request-diff.action";
import {
	createPullRequestDiffsAdapter,
	PullRequestDiffsAdapterToken,
} from "./adapters/pull-request-diffs.adapter";
import {
	createGetCommitDiffHandler,
	GetCommitDiffCommand,
} from "./commands/get-commit-diff.command";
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
	bus.register(
		GetCommitDiffCommand,
		createGetCommitDiffHandler(container.resolve(PullRequestDiffsAdapterToken)),
	);
	const thenOpen = container.resolve(ThenOpenRegistryToken);
	thenOpen.register(GetPullRequestDiffCommand, (payload, diffId) =>
		pullRequestDiffHref(payload, diffId),
	);
	thenOpen.register(GetCommitDiffCommand, (payload, diffId) =>
		pullRequestDiffHref(payload, diffId),
	);
}

/**
 * "View diff" on a pull request's tag (#445, docs/design/diff-view.md §3, source B): the diff of a pull request the
 * thread references, read by the hub from the org's GitHub connection (`get_pull_request_diff`) and opened in the diff
 * view (the diffs feature). A commit's tag has it too (#850, `get_commit_diff`, one version and nothing to compare).
 * The thread's tags offer it (`PullRequestDiffHostView`), `⌘K` too.
 */
export const pullRequestDiffsFeature = defineFeature({
	name: "pull-request-diffs",
	actions: [...pullRequestDiffActions, ...commitDiffActions],
	register: ({ container, bus }) => registerPullRequestDiffs(container, bus),
});

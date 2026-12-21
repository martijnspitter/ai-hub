import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { diffComparisonActions } from "./actions/diff-comparison.action";
import {
	createDiffComparisonsAdapter,
	DiffComparisonsAdapterToken,
} from "./adapters/diff-comparisons.adapter";
import {
	ChangeDiffComparisonCommand,
	changeDiffComparisonHandler,
} from "./commands/change-diff-comparison.command";
import {
	createGetDiffComparisonHandler,
	GetDiffComparisonCommand,
} from "./commands/get-diff-comparison.command";
import { comparisonHref } from "./services/diff-comparison-href.mapper";
import {
	DiffComparisonsService,
	DiffComparisonsServiceToken,
} from "./services/diff-comparisons.service";
import { diffComparisonsReducer } from "./store/diff-comparisons.slice";

function registerDiffComparisons(container: Container, bus: CommandBus): void {
	container
		.register(DiffComparisonsAdapterToken, (c) =>
			createDiffComparisonsAdapter(c.resolve(HubApiClientToken)),
		)
		.register(
			DiffComparisonsServiceToken,
			(c) => new DiffComparisonsService(c.resolve(CommandBusToken)),
		);
	container
		.resolve(ThenOpenRegistryToken)
		.register(GetDiffComparisonCommand, (payload, id) => comparisonHref(payload, id));
	bus
		.register(
			GetDiffComparisonCommand,
			createGetDiffComparisonHandler(container.resolve(DiffComparisonsAdapterToken)),
		)
		.register(ChangeDiffComparisonCommand, changeDiffComparisonHandler);
}

/**
 * Comparing a diff with an earlier version (#849, docs/design/diff-view.md §4): "what changed since v1". The hub asks the
 * source for the change between two versions' commits (`get_diff_comparison`) and keeps it as a diff of its own, which the
 * diffs feature draws like any other; this feature is the picker of the earlier versions, what an open comparison says
 * about itself (its lines take no comments, they stay on their versions) and the hub's refusals said in place.
 */
export const diffComparisonsFeature = defineFeature({
	name: "diff-comparisons",
	reducers: { diffComparisons: diffComparisonsReducer },
	actions: [...diffComparisonActions],
	register: ({ container, bus }) => registerDiffComparisons(container, bus),
});

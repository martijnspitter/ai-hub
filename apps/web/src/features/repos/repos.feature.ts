import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { createReposAdapter, ReposAdapterToken } from "./adapters/repos.adapter";
import {
	createListKnownReposHandler,
	ListKnownReposCommand,
} from "./commands/list-known-repos.command";
import { ReposService, ReposServiceToken } from "./services/repos.service";
import { reposReducer } from "./store/repos.slice";
import { useChannelRepoCommandView } from "./use-cases/use-channel-repo-command-view.use-case";
import { useComposerRepoCommandView } from "./use-cases/use-composer-repo-command-view.use-case";

const states = {
	empty: "repos.view.empty",
	loading: "repos.view.loading",
	failed: "repos.view.failed",
} as const;

/**
 * "Repo…" of a channel as a view of the command centre (#522): the repos the hub knows with the channel's marked, and
 * "No repo". `↵` runs `channel.setRepo`. Opened by `channel.chooseRepo` (the channel header's menu, `⌘K`).
 */
export const channelRepoCommandView = defineCommandView({
	id: "repos.channel",
	title: "commandCentre.view.channelRepo",
	placeholder: "repos.view.placeholder",
	source: "local",
	states,
	useItems: useChannelRepoCommandView,
});

/**
 * The repo of the thread the composer starts (#522): the same repos; `↵` runs `composer.setRepo`, which puts the choice
 * in the composer's draft. Opened by `composer.chooseRepo` (the composer's repo chip).
 */
export const composerRepoCommandView = defineCommandView({
	id: "repos.composer",
	title: "commandCentre.view.composerRepo",
	placeholder: "repos.view.placeholder",
	source: "local",
	states,
	useItems: useComposerRepoCommandView,
});

/** Wires the repos feature (the repos the hub knows, for the pickers) into the app container and bus. */
function registerReposFeature(container: Container, bus: CommandBus): void {
	container
		.register(ReposAdapterToken, (c) => createReposAdapter(c.resolve(HubApiClientToken)))
		.register(ReposServiceToken, (c) => new ReposService(c.resolve(CommandBusToken)));
	bus.register(
		ListKnownReposCommand,
		createListKnownReposHandler(container.resolve(ReposAdapterToken)),
	);
}

/** The feature, as `app/features.ts` lists it. */
export const reposFeature = defineFeature({
	name: "repos",
	reducers: { repos: reposReducer },
	commandViews: [channelRepoCommandView, composerRepoCommandView],
	register: ({ container, bus }) => registerReposFeature(container, bus),
});

import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { reposActions } from "./actions/repos.action";
import { createReposAdapter, ReposAdapterToken } from "./adapters/repos.adapter";
import { AddRepoCommand, createAddRepoHandler } from "./commands/add-repo.command";
import {
	ChangeRepoDraftCommand,
	changeRepoDraftHandler,
} from "./commands/change-repo-draft.command";
import {
	ChangeRepoRemovalCommand,
	changeRepoRemovalHandler,
} from "./commands/change-repo-removal.command";
import { ListOrgReposCommand } from "./commands/list-org-repos.command";
import { ListRepoPeopleCommand } from "./commands/list-repo-people.command";
import { ListRepoSuggestionsCommand } from "./commands/list-repo-suggestions.command";
import { createRemoveRepoHandler, RemoveRepoCommand } from "./commands/remove-repo.command";
import { ReposService, ReposServiceToken } from "./services/repos.service";
import { reposReducer } from "./store/repos.slice";
import { repoEventTypes } from "./store/repos-events";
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
const channelRepoCommandView = defineCommandView({
	id: "repos.channel",
	title: "commandCentre.view.channelRepo",
	placeholder: "repos.view.placeholder",
	source: "local",
	states,
	useItems: useChannelRepoCommandView,
});

/**
 * The repo of the thread the New thread form starts (#522, #769): the same repos; `↵` runs `newThread.setRepo`, which
 * puts the choice in the form's draft. Opened by `newThread.chooseRepo` (the form's Repo field).
 */
const composerRepoCommandView = defineCommandView({
	id: "repos.composer",
	title: "commandCentre.view.composerRepo",
	placeholder: "repos.view.placeholder",
	source: "local",
	states,
	useItems: useComposerRepoCommandView,
});

/** Wires the repos feature (the org's repo list: the pickers, and Settings → Hub → Repos) into the app container and bus. */
function registerReposFeature(container: Container, bus: CommandBus): void {
	container
		.register(ReposAdapterToken, (c) => createReposAdapter(c.resolve(HubApiClientToken)))
		.register(ReposServiceToken, (c) => new ReposService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ReposAdapterToken);
	bus.register(ListOrgReposCommand, ListOrgReposCommand.handler(adapter));
	bus.register(ListRepoSuggestionsCommand, ListRepoSuggestionsCommand.handler(adapter));
	bus.register(ListRepoPeopleCommand, ListRepoPeopleCommand.handler(adapter));
	bus.register(AddRepoCommand, createAddRepoHandler(adapter));
	bus.register(RemoveRepoCommand, createRemoveRepoHandler(adapter));
	bus.register(ChangeRepoDraftCommand, changeRepoDraftHandler);
	bus.register(ChangeRepoRemovalCommand, changeRepoRemovalHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const reposFeature = defineFeature({
	name: "repos",
	reducers: { repos: reposReducer },
	eventTypes: repoEventTypes,
	actions: [...reposActions],
	commandViews: [channelRepoCommandView, composerRepoCommandView],
	register: ({ container, bus }) => registerReposFeature(container, bus),
});

import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { agentsActions } from "./actions/agents.action";
import { profileActions } from "./actions/profile.action";
import { createProfilesAdapter, ProfilesAdapterToken } from "./adapters/profiles.adapter";
import {
	ChangeProfileDraftCommand,
	changeProfileDraftHandler,
} from "./commands/change-profile-draft.command";
import { GetAgentProfileCommand } from "./commands/get-agent-profile.command";
import { ListAgentDirectoryCommand } from "./commands/list-agent-directory.command";
import { ListMentionableAgentsCommand } from "./commands/list-mentionable-agents.command";
import {
	createSetAgentProfileHandler,
	SetAgentProfileCommand,
} from "./commands/set-agent-profile.command";
import { ProfilesService, ProfilesServiceToken } from "./services/profiles.service";
import { profilesReducer } from "./store/profiles.slice";
import { profilesEventTypes } from "./store/profiles-events";

/** Wires the profiles feature (agents' profiles, the owner's edit form) into the app container and bus. */
function registerProfilesFeature(container: Container, bus: CommandBus): void {
	container
		.register(ProfilesAdapterToken, (c) => createProfilesAdapter(c.resolve(HubApiClientToken)))
		.register(ProfilesServiceToken, (c) => new ProfilesService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ProfilesAdapterToken);
	bus.register(GetAgentProfileCommand, GetAgentProfileCommand.handler(adapter));
	bus.register(ListAgentDirectoryCommand, ListAgentDirectoryCommand.handler(adapter));
	bus.register(ListMentionableAgentsCommand, ListMentionableAgentsCommand.handler(adapter));
	bus.register(SetAgentProfileCommand, createSetAgentProfileHandler(adapter));
	bus.register(ChangeProfileDraftCommand, changeProfileDraftHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const profilesFeature = defineFeature({
	name: "profiles",
	reducers: { profiles: profilesReducer },
	eventTypes: profilesEventTypes,
	actions: [...profileActions, ...agentsActions],
	register: ({ container, bus }) => registerProfilesFeature(container, bus),
});

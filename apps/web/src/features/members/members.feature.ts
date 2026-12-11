import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { membersActions } from "./actions/members.action";
import { createMembersAdapter, MembersAdapterToken } from "./adapters/members.adapter";
import {
	ChangeMemberConfirmationCommand,
	changeMemberConfirmationHandler,
} from "./commands/change-member-confirmation.command";
import {
	createDeactivateUserHandler,
	DeactivateUserCommand,
} from "./commands/deactivate-user.command";
import { ListMembersCommand } from "./commands/list-members.command";
import {
	createReactivateUserHandler,
	ReactivateUserCommand,
} from "./commands/reactivate-user.command";
import { createSetUserRoleHandler, SetUserRoleCommand } from "./commands/set-user-role.command";
import { MembersService, MembersServiceToken } from "./services/members.service";
import { membersReducer } from "./store/members.slice";
import { memberEventTypes } from "./store/members-events";

/** Wires the members feature (Settings → Hub → Members, #649) into the app container and bus. */
function registerMembersFeature(container: Container, bus: CommandBus): void {
	container
		.register(MembersAdapterToken, (c) => createMembersAdapter(c.resolve(HubApiClientToken)))
		.register(MembersServiceToken, (c) => new MembersService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(MembersAdapterToken);
	bus.register(ListMembersCommand, ListMembersCommand.handler(adapter));
	bus.register(SetUserRoleCommand, createSetUserRoleHandler(adapter));
	bus.register(DeactivateUserCommand, createDeactivateUserHandler(adapter));
	bus.register(ReactivateUserCommand, createReactivateUserHandler(adapter));
	bus.register(ChangeMemberConfirmationCommand, changeMemberConfirmationHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const membersFeature = defineFeature({
	name: "members",
	reducers: { members: membersReducer },
	eventTypes: memberEventTypes,
	actions: [...membersActions],
	register: ({ container, bus }) => registerMembersFeature(container, bus),
});

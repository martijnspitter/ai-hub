import { EventStreamAdapterToken } from "@/core/adapters/event-stream.adapter";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { SignOutHooksToken } from "@/core/adapters/sign-out-hooks.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createLoginAdapter, LoginAdapterToken } from "./adapters/login.adapter";
import { createSessionAdapter, SessionAdapterToken } from "./adapters/session.adapter";
import { ChangeDevLoginCommand, changeDevLoginHandler } from "./commands/change-dev-login.command";
import {
	ChangeProfileFormCommand,
	changeProfileFormHandler,
} from "./commands/change-profile-form.command";
import {
	CreateDevSessionCommand,
	createCreateDevSessionHandler,
} from "./commands/create-dev-session.command";
import {
	createDeleteSessionHandler,
	DeleteSessionCommand,
} from "./commands/delete-session.command";
import { createGetBootstrapHandler, GetBootstrapCommand } from "./commands/get-bootstrap.command";
import { createGetMeHandler, GetMeCommand } from "./commands/get-me.command";
import {
	createListLoginProvidersHandler,
	ListLoginProvidersCommand,
} from "./commands/list-login-providers.command";
import { createSetMeHandler, SetMeCommand } from "./commands/set-me.command";
import {
	createTakeLoginErrorHandler,
	TakeLoginErrorCommand,
} from "./commands/take-login-error.command";
import { SessionService, SessionServiceToken } from "./services/session.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerSessionFeature(container: Container, bus: CommandBus): void {
	container
		.register(SessionAdapterToken, (c) => createSessionAdapter(c.resolve(HubApiClientToken)))
		.register(LoginAdapterToken, (c) => createLoginAdapter(c.resolve(HubApiClientToken)))
		.register(SessionServiceToken, (c) => new SessionService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(SessionAdapterToken);
	const login = container.resolve(LoginAdapterToken);
	const eventStream = container.resolve(EventStreamAdapterToken);
	bus
		.register(GetBootstrapCommand, createGetBootstrapHandler(adapter, eventStream))
		.register(CreateDevSessionCommand, createCreateDevSessionHandler(adapter))
		.register(
			DeleteSessionCommand,
			createDeleteSessionHandler(adapter, eventStream, container.resolve(SignOutHooksToken)),
		)
		.register(ListLoginProvidersCommand, createListLoginProvidersHandler(login))
		.register(TakeLoginErrorCommand, createTakeLoginErrorHandler(login))
		.register(ChangeDevLoginCommand, changeDevLoginHandler)
		.register(ChangeProfileFormCommand, changeProfileFormHandler)
		.register(GetMeCommand, createGetMeHandler(adapter))
		.register(SetMeCommand, createSetMeHandler(adapter));
}

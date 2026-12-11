import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { connectionsActions } from "./actions/connections.action";
import {
	ConnectionInputAdapterToken,
	createConnectionInputAdapter,
} from "./adapters/connection-input.adapter";
import { ConnectionsAdapterToken, createConnectionsAdapter } from "./adapters/connections.adapter";
import {
	ChangeConnectionDraftCommand,
	changeConnectionDraftHandler,
} from "./commands/change-connection-draft.command";
import {
	ChangeConnectionRevocationCommand,
	changeConnectionRevocationHandler,
} from "./commands/change-connection-revocation.command";
import {
	CreateConnectionCommand,
	createCreateConnectionHandler,
} from "./commands/create-connection.command";
import {
	createGenerateWebhookSecretHandler,
	GenerateWebhookSecretCommand,
} from "./commands/generate-webhook-secret.command";
import { ListConnectionsCommand } from "./commands/list-connections.command";
import {
	createPickPrivateKeyHandler,
	PickPrivateKeyCommand,
} from "./commands/pick-private-key.command";
import {
	createRevokeConnectionHandler,
	RevokeConnectionCommand,
} from "./commands/revoke-connection.command";
import { ConnectionsService, ConnectionsServiceToken } from "./services/connections.service";
import { connectionsReducer } from "./store/connections.slice";
import { connectionEventTypes } from "./store/connections-events";

/** Wires the connections feature (Settings → Hub → Connections, #650) into the app container and bus. */
function registerConnectionsFeature(container: Container, bus: CommandBus): void {
	container
		.register(ConnectionsAdapterToken, (c) =>
			createConnectionsAdapter(c.resolve(HubApiClientToken)),
		)
		.register(ConnectionInputAdapterToken, () => createConnectionInputAdapter())
		.register(ConnectionsServiceToken, (c) => new ConnectionsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ConnectionsAdapterToken);
	const input = container.resolve(ConnectionInputAdapterToken);
	bus.register(ListConnectionsCommand, ListConnectionsCommand.handler(adapter));
	bus.register(CreateConnectionCommand, createCreateConnectionHandler(adapter));
	bus.register(RevokeConnectionCommand, createRevokeConnectionHandler(adapter));
	bus.register(ChangeConnectionDraftCommand, changeConnectionDraftHandler);
	bus.register(ChangeConnectionRevocationCommand, changeConnectionRevocationHandler);
	bus.register(PickPrivateKeyCommand, createPickPrivateKeyHandler(input));
	bus.register(GenerateWebhookSecretCommand, createGenerateWebhookSecretHandler(input));
}

/** The feature, as `app/features.ts` lists it. */
export const connectionsFeature = defineFeature({
	name: "connections",
	reducers: { connections: connectionsReducer },
	eventTypes: connectionEventTypes,
	actions: [...connectionsActions],
	register: ({ container, bus }) => registerConnectionsFeature(container, bus),
});

import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { ChannelsAdapterToken, createChannelsAdapter } from "./adapters/channels.adapter";
import { AddReactionCommand, createAddReactionHandler } from "./commands/add-reaction.command";
import { CloseThreadCommand, createCloseThreadHandler } from "./commands/close-thread.command";
import {
	CreateChannelCommand,
	createCreateChannelHandler,
} from "./commands/create-channel.command";
import { createGetThreadHandler, GetThreadCommand } from "./commands/get-thread.command";
import { createJoinChannelHandler, JoinChannelCommand } from "./commands/join-channel.command";
import { createListChannelsHandler, ListChannelsCommand } from "./commands/list-channels.command";
import { createListThreadsHandler, ListThreadsCommand } from "./commands/list-threads.command";
import {
	createRemoveReactionHandler,
	RemoveReactionCommand,
} from "./commands/remove-reaction.command";
import { createReopenThreadHandler, ReopenThreadCommand } from "./commands/reopen-thread.command";
import {
	createSetChannelNotifyHandler,
	SetChannelNotifyCommand,
} from "./commands/set-channel-notify.command";
import {
	createSetChannelRepoHandler,
	SetChannelRepoCommand,
} from "./commands/set-channel-repo.command";
import {
	createSetThreadNotifyHandler,
	SetThreadNotifyCommand,
} from "./commands/set-thread-notify.command";
import { ChannelsService, ChannelsServiceToken } from "./services/channels.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerChannelsFeature(
	container: Container,
	bus: CommandBus,
	navigate: (path: string) => void,
): void {
	container
		.register(ChannelsAdapterToken, (c) => createChannelsAdapter(c.resolve(HubApiClientToken)))
		.register(ChannelsServiceToken, (c) => new ChannelsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(ChannelsAdapterToken);
	bus
		.register(ListChannelsCommand, createListChannelsHandler(adapter))
		.register(ListThreadsCommand, createListThreadsHandler(adapter))
		.register(GetThreadCommand, createGetThreadHandler(adapter))
		.register(JoinChannelCommand, createJoinChannelHandler(adapter, navigate))
		.register(CreateChannelCommand, createCreateChannelHandler(adapter, navigate))
		.register(CloseThreadCommand, createCloseThreadHandler(adapter))
		.register(ReopenThreadCommand, createReopenThreadHandler(adapter))
		.register(AddReactionCommand, createAddReactionHandler(adapter))
		.register(RemoveReactionCommand, createRemoveReactionHandler(adapter))
		.register(SetChannelNotifyCommand, createSetChannelNotifyHandler(adapter))
		.register(SetChannelRepoCommand, createSetChannelRepoHandler(adapter))
		.register(SetThreadNotifyCommand, createSetThreadNotifyHandler(adapter));
}

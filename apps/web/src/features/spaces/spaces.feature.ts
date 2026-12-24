import { defineCommandView } from "@/core/actions/command-view";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { channelBrowseActions } from "./actions/channel-browse.action";
import { channelsWhereAll } from "./services/channels-view.mapper";
import { directWhereAll } from "./services/direct-view.mapper";
import { SpacesService, SpacesServiceToken } from "./services/spaces.service";
import { useChannelsCommandView } from "./use-cases/use-channels-command-view.use-case";
import { useDirectCommandView } from "./use-cases/use-direct-command-view.use-case";
import { ChannelDetailView } from "./views/channel-detail.view";
import { DirectDetailView } from "./views/direct-detail.view";

/**
 * "Start a direct conversation" as a view of the command centre (#447): the people and agents you can talk to,
 * filtered as you type, a People / Agents dropdown, and the conversation so far in the detail pane. `g d` and the
 * root row open it; `↵` starts (or continues) the conversation and opens it.
 */
const directCommandView = defineCommandView({
	id: "chat.direct",
	resumable: true,
	title: "commandCentre.view.direct",
	placeholder: "chat.direct.placeholder",
	source: "local",
	accessory: { label: "chat.direct.where.label", defaultOption: directWhereAll },
	Detail: DirectDetailView,
	states: {
		empty: "chat.direct.empty",
		loading: "chat.direct.loading",
		failed: "chat.direct.failed",
	},
	useItems: useDirectCommandView,
});

/**
 * Browse, join or create channels as a view of the command centre (#448): every channel you may see, filtered as you
 * type, an All / Joined / Not joined dropdown, the topic and latest threads in the detail pane. `g c`, the root row and
 * the sidebar's "+" open it; `↵` opens (joining first when you are not in), `⌘↵` only joins, and when nothing matches the
 * one row creates the channel the typed text names.
 */
const channelsCommandView = defineCommandView({
	id: "chat.channels",
	resumable: true,
	title: "commandCentre.view.channels",
	placeholder: "channels.view.placeholder",
	source: "local",
	accessory: { label: "channels.view.where.label", defaultOption: channelsWhereAll },
	Detail: ChannelDetailView,
	states: {
		empty: "channels.view.empty",
		loading: "channels.view.loading",
		failed: "channels.view.failed",
	},
	useItems: useChannelsCommandView,
});

/** Wires the feature's service into the app container. */
function registerSpacesFeature(container: Container): void {
	container.register(SpacesServiceToken, (c) => new SpacesService(c.resolve(CommandBusToken)));
}

/** The feature, as `app/features.ts` lists it. */
export const spacesFeature = defineFeature({
	name: "spaces",
	actions: [...channelBrowseActions],
	commandViews: [channelsCommandView, directCommandView],
	register: ({ container }) => registerSpacesFeature(container),
});

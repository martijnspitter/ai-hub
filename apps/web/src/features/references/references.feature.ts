import { defineCommandView } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { defineFeature, type FeatureContext } from "@/core/di/feature";
import { paths } from "@/shared/lib/paths";
import { referencesActions } from "./actions/references.action";
import { createLinearAdapter, LinearAdapterToken } from "./adapters/linear.adapter";
import {
	CreateThreadFromIssueCommand,
	createCreateThreadFromIssueHandler,
} from "./commands/create-thread-from-issue.command";
import {
	createLinkThreadIssueHandler,
	LinkThreadIssueCommand,
} from "./commands/link-thread-issue.command";
import {
	createUnlinkThreadIssueHandler,
	UnlinkThreadIssueCommand,
} from "./commands/unlink-thread-issue.command";
import { useCreateThreadCommandView } from "./use-cases/use-create-thread-command-view.use-case";
import { useLinkIssueCommandView } from "./use-cases/use-link-issue-command-view.use-case";

const states = {
	idle: { title: "linear.view.idle", help: ["linear.view.idle.help"] },
	empty: "linear.view.empty",
	loading: "linear.view.loading",
	failed: "linear.view.failed",
} as const;

/**
 * "Link a Linear issue…" as a view of the command centre (#643): paste a key or URL, `↵` links it to the open thread
 * (`references.link`). The view lists one row, for the issue the text names; the hub says whether it may be linked.
 */
const linkIssueCommandView = defineCommandView({
	id: "references.linkIssue",
	title: "commandCentre.view.linkIssue",
	placeholder: "linear.link.placeholder",
	source: "remote",
	states,
	useItems: useLinkIssueCommandView,
});

/** "Start a thread from a Linear issue…" (#643): the same paste, `↵` starts a linked thread in the open channel. */
const createThreadCommandView = defineCommandView({
	id: "references.createThread",
	title: "commandCentre.view.createThreadFromIssue",
	placeholder: "linear.link.placeholder",
	source: "remote",
	states,
	useItems: useCreateThreadCommandView,
});

/** The Linear commands: link, unlink and start a thread from an issue. */
function registerReferencesFeature({ container, bus, thenOpen }: FeatureContext): void {
	container.register(LinearAdapterToken, (c) => createLinearAdapter(c.resolve(HubApiClientToken)));
	const adapter = container.resolve(LinearAdapterToken);
	thenOpen.register(CreateThreadFromIssueCommand, ({ channelName }, threadId) =>
		paths.channelThread(channelName, threadId),
	);
	bus
		.register(LinkThreadIssueCommand, createLinkThreadIssueHandler(adapter))
		.register(UnlinkThreadIssueCommand, createUnlinkThreadIssueHandler(adapter))
		.register(CreateThreadFromIssueCommand, createCreateThreadFromIssueHandler(adapter));
}

/**
 * The feature, as `app/features.ts` lists it. It maps and draws the Overview's pull requests and Linear issues
 * (mappers, views, copy) and links and unlinks Linear issues (actions, commands, the command centre's views).
 */
export const referencesFeature = defineFeature({
	name: "references",
	actions: [...referencesActions],
	commandViews: [linkIssueCommandView, createThreadCommandView],
	// The core `services` slice shows Linear only while the org has it connected (ADR-0037 decision 15).
	eventTypes: ["connection.created", "connection.revoked"],
	register: registerReferencesFeature,
});

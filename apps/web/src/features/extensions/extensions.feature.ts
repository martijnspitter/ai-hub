import { defineCommandForm } from "@/core/actions/command-view";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import { ThenOpenRegistryToken } from "@/core/commands/then-open";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import { extensionsActions } from "./actions/extensions.action";
import { createExtensionsAdapter, ExtensionsAdapterToken } from "./adapters/extensions.adapter";
import { ChangeFormCommand, changeFormHandler } from "./commands/change-form.command";
import { GetThreadReferencesCommand } from "./commands/get-thread-references.command";
import { ListCommandsCommand } from "./commands/list-commands.command";
import { NeedsThreadCommand, needsThreadHandler } from "./commands/needs-thread.command";
import { createRunCommandHandler, RunCommandCommand } from "./commands/run-command.command";
import { ExtensionsService, ExtensionsServiceToken } from "./services/extensions.service";
import { extensionsReducer } from "./store/extensions.slice";
import { extensionsEventTypes } from "./store/extensions-events";
import { ArgumentFormView } from "./views/argument-form.view";

/** The id of the form view `commandCentre.push` opens for a command with arguments (`param`: `<extension>/<command>`). */
export const argumentsViewId = "extensions.arguments";

/**
 * The argument form of an extension's command (#668): a form view of the command centre, not a list. It acts on the
 * thread on screen behind the command centre, so it is never resumed (#648).
 */
const argumentsCommandView = defineCommandForm({
	id: argumentsViewId,
	title: "extensions.view.arguments",
	Form: ArgumentFormView,
});

/** Wires the extensions feature (your linked commands in `⌘K` and the composer, #668) into the app container and bus. */
function registerExtensionsFeature(container: Container, bus: CommandBus): void {
	container
		.register(ExtensionsAdapterToken, (c) => createExtensionsAdapter(c.resolve(HubApiClientToken)))
		.register(
			ExtensionsServiceToken,
			(c) => new ExtensionsService(c.resolve(CommandBusToken), c.resolve(ViewScopeServiceToken)),
		);
	// A command started in a new thread (`space`, #769) opens the thread the hub made for it.
	container
		.resolve(ThenOpenRegistryToken)
		.register(RunCommandCommand, (_, threadId) => paths.thread(threadId));
	const adapter = container.resolve(ExtensionsAdapterToken);
	bus
		.register(ListCommandsCommand, ListCommandsCommand.handler(adapter))
		.register(GetThreadReferencesCommand, GetThreadReferencesCommand.handler(adapter))
		.register(RunCommandCommand, createRunCommandHandler(adapter))
		.register(ChangeFormCommand, changeFormHandler)
		.register(NeedsThreadCommand, needsThreadHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const extensionsFeature = defineFeature({
	name: "extensions",
	reducers: { extensions: extensionsReducer },
	eventTypes: extensionsEventTypes,
	actions: [...extensionsActions],
	commandViews: [argumentsCommandView],
	register: ({ container, bus }) => registerExtensionsFeature(container, bus),
});

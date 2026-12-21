import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { orgActions } from "./actions/org.action";
import { createOrgAdapter, OrgAdapterToken } from "./adapters/org.adapter";
import { ChangeOrgDraftCommand, changeOrgDraftHandler } from "./commands/change-org-draft.command";
import { GetOrgCommand } from "./commands/get-org.command";
import { GetOrgSettingsCommand } from "./commands/get-org-settings.command";
import { createSetOrgHandler, SetOrgCommand } from "./commands/set-org.command";
import { OrgService, OrgServiceToken } from "./services/org.service";
import { orgReducer } from "./store/org.slice";
import { orgEventTypes } from "./store/org-events";

/** Wires the org feature (the Org's name everywhere, Settings → Hub → Org, ADR-0035) into the app container and bus. */
function registerOrgFeature(container: Container, bus: CommandBus): void {
	container
		.register(OrgAdapterToken, (c) => createOrgAdapter(c.resolve(HubApiClientToken)))
		.register(OrgServiceToken, (c) => new OrgService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(OrgAdapterToken);
	bus.register(GetOrgCommand, GetOrgCommand.handler(adapter));
	bus.register(GetOrgSettingsCommand, GetOrgSettingsCommand.handler(adapter));
	bus.register(SetOrgCommand, createSetOrgHandler(adapter));
	bus.register(ChangeOrgDraftCommand, changeOrgDraftHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const orgFeature = defineFeature({
	name: "org",
	reducers: { org: orgReducer },
	eventTypes: orgEventTypes,
	actions: [...orgActions],
	register: ({ container, bus }) => registerOrgFeature(container, bus),
});

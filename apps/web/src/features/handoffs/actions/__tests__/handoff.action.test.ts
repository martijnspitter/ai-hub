import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeHandoffDraftCommand } from "../../commands/change-handoff-draft.command";
import { CreateHandoffCommand } from "../../commands/create-handoff.command";
import { handoffActions } from "../handoff.action";

const [choose, compose, create] = handoffActions;
const request = { agent: "bob/agent", threadId: "msg_1", what: "Add the column.", repo: "" };

describe("handoff.choose", () => {
	it("opens the agent view while a channel's thread is open", () => {
		expect(choose?.command(contextOf({ threadId: "msg_1", threadInChannel: "true" }))).toEqual(
			OpenCommandViewCommand({ view: "handoff.agent" }),
		);
	});

	it("is not offered without a thread, or in a direct conversation's", () => {
		expect(choose?.command(emptyActionContext)).toBeNull();
		expect(choose?.command(contextOf({ threadId: "msg_1" }))).toBeNull();
	});
});

describe("handoff.compose", () => {
	it("opens the form of the thread with the agent set", () => {
		expect(compose?.command(contextOf({ agent: "bob/agent", threadId: "msg_1" }))).toEqual(
			ChangeHandoffDraftCommand({
				threadId: "msg_1",
				change: { open: true, agent: "bob/agent" },
			}),
		);
		expect(compose?.command(contextOf({ threadId: "msg_1" }))).toBeNull();
	});
});

describe("handoff.create", () => {
	it("asks the agent to take on the work", () => {
		expect(create?.command(contextOf({ ...request }))).toEqual(CreateHandoffCommand({ request }));
	});

	it("creates nothing without an agent, a thread and what to do", () => {
		expect(create?.command(emptyActionContext)).toBeNull();
	});
});

import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CreateHandoffCommand } from "../../commands/create-handoff.command";
import { handoffActions } from "../handoff.action";

const [create] = handoffActions;
const request = { agent: "bob/agent", threadId: "msg_1", what: "Add the column.", repo: "" };

describe("handoff.create", () => {
	it("asks the agent to take on the work", () => {
		expect(create?.command(contextOf({ ...request }))).toEqual(CreateHandoffCommand({ request }));
	});

	it("creates nothing without an agent, a thread and what to do", () => {
		expect(create?.command(emptyActionContext)).toBeNull();
	});
});

import { describe, expect, it } from "vitest";
import { defineCommand } from "@/core/commands/command";
import { addressedOpened } from "../addressed.slice";
import { addressedSettlers } from "../addressed-settlers";

const CreateDirectConversationCommand = defineCommand<
	{ readonly handles: readonly string[] },
	string
>("create_direct_conversation", "remote");
const settle = addressedSettlers.create_direct_conversation;

describe("opening a conversation through an agent", () => {
	it("tells the conversation who its messages are for", () => {
		const command = CreateDirectConversationCommand({ handles: ["anna/agent"] });

		expect(settle?.(command, { ok: true, value: "spc_dm" })).toEqual(
			addressedOpened({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);
	});

	it("takes only the agents among several handles", () => {
		const command = CreateDirectConversationCommand({ handles: ["bob", "carol/agent"] });

		expect(settle?.(command, { ok: true, value: "spc_dm" })).toEqual(
			addressedOpened({ conversationId: "spc_dm", handles: ["carol/agent"] }),
		);
	});

	it("says nothing for a conversation with people only", () => {
		const command = CreateDirectConversationCommand({ handles: ["bob"] });

		expect(settle?.(command, { ok: true, value: "spc_dm" })).toBeNull();
	});

	it("says nothing when the hub refused", () => {
		const command = CreateDirectConversationCommand({ handles: ["anna/agent"] });

		expect(settle?.(command, { ok: false, failure: { code: "x", title: "no" } })).toBeNull();
	});
});

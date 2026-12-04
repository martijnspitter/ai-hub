import { describe, expect, it } from "vitest";
import { paths } from "../paths";

describe("paths", () => {
	it("builds the router's paths and escapes what the person or hub named", () => {
		expect(paths.channelThread("dev", "msg_1")).toBe("/channels/dev/threads/msg_1");
		expect(paths.conversationThread("spc_1", "msg_1")).toBe("/direct/spc_1/threads/msg_1");
		expect(paths.meThread("msg_1")).toBe("/me/threads/msg_1");
		expect(paths.agentProfile("agt_1")).toBe("/agents/agt_1");
		expect(paths.channel("a/b c")).toBe("/channels/a%2Fb%20c");
	});
});

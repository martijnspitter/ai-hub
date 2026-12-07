import { describe, expect, it } from "vitest";
import { createSignOutHooks } from "../sign-out-hooks.adapter";

describe("sign-out hooks", () => {
	it("runs every hook in order, and a failing one doesn't stop the rest or throw", async () => {
		const ran: string[] = [];
		const hooks = createSignOutHooks();
		hooks.add(async () => void ran.push("first"));
		hooks.add(() => Promise.reject(new Error("hub unreachable")));
		hooks.add(async () => void ran.push("third"));

		await hooks.run();

		expect(ran).toEqual(["first", "third"]);
	});
});

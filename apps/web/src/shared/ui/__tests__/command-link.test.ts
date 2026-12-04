import { describe, expect, it } from "vitest";
import { isActivePath } from "../command-link";

describe("isActivePath", () => {
	it("is active on the path itself and below it", () => {
		expect(isActivePath("/channels/dev", "/channels/dev")).toBe(true);
		expect(isActivePath("/channels/dev", "/channels/dev/threads/msg_1")).toBe(true);
		expect(isActivePath("/channels/dev", "/channels/devops")).toBe(false);
		expect(isActivePath("/channels", "/inbox")).toBe(false);
	});

	it("is active only on the exact path when it must be", () => {
		expect(isActivePath("/channels/dev/threads/msg_1", "/channels/dev/threads/msg_1", true)).toBe(
			true,
		);
		expect(isActivePath("/channels/dev", "/channels/dev/threads/msg_1", true)).toBe(false);
	});

	it("treats / as the work page only, and ignores a trailing slash, query and hash", () => {
		expect(isActivePath("/", "/")).toBe(true);
		expect(isActivePath("/", "/inbox")).toBe(false);
		expect(isActivePath("/inbox/", "/inbox")).toBe(true);
		expect(isActivePath("/inbox?x=1#y", "/inbox")).toBe(true);
	});
});

import { describe, expect, it } from "vitest";
import { toThreadMoves } from "../thread-moves.mapper";

const link = { kind: "channel", channel: "dev" } as const;
const ids = ["msg_a", "msg_b", "msg_c"];

describe("toThreadMoves", () => {
	it("goes to the neighbours, the first and the last thread of the list", () => {
		expect(toThreadMoves(link, ids, "msg_b")).toEqual({
			previousPath: "/channels/dev/threads/msg_a",
			nextPath: "/channels/dev/threads/msg_c",
			firstPath: "/channels/dev/threads/msg_a",
			lastPath: "/channels/dev/threads/msg_c",
		});
	});

	it("has nowhere to go past the ends", () => {
		expect(toThreadMoves(link, ids, "msg_a")).toMatchObject({ previousPath: "", firstPath: "" });
		expect(toThreadMoves(link, ids, "msg_c")).toMatchObject({ nextPath: "", lastPath: "" });
	});

	it("goes nowhere from a thread that isn't in the list", () => {
		expect(toThreadMoves(link, ids, "msg_x")).toMatchObject({ previousPath: "", nextPath: "" });
	});
});

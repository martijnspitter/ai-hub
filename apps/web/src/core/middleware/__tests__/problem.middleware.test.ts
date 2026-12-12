import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem, HubUnreachable } from "@/core/adapters/hub-api.adapter";
import { defineCommand, withQuietFailure } from "@/core/commands/command";
import { CommandBus } from "@/core/commands/command-bus";
import { noticeRaised } from "@/core/store/notices.slice";
import { createProblemMiddleware, HUB_UNREACHABLE } from "../problem.middleware";

const PostThing = defineCommand<void, void>("post_thing", "remote");

describe("problem middleware", () => {
	function busThrowing(error: unknown) {
		const dispatched: UnknownAction[] = [];
		const bus = new CommandBus(() => {}, [
			createProblemMiddleware((action) => dispatched.push(action)),
		]).register(PostThing, () => {
			throw error;
		});
		return { bus, dispatched };
	}

	it("maps problem+json to a failure and raises one notice", async () => {
		const { bus, dispatched } = busThrowing(
			new HubApiProblem({
				type: "about:blank",
				title: "Conflict",
				status: 409,
				code: "channel_name_taken",
				hint: "Pick another name.",
			}),
		);

		const result = await bus.execute(PostThing());

		const failure = {
			code: "channel_name_taken",
			title: "Conflict",
			status: 409,
			hint: "Pick another name.",
		};
		expect(result).toEqual({ ok: false, failure });
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject({ type: noticeRaised.type, payload: { failure } });
	});

	it("keeps the problem's detail and the fields it names", async () => {
		const { bus } = busThrowing(
			new HubApiProblem({
				type: "about:blank",
				title: "Unprocessable Entity",
				status: 422,
				code: "missing_argument",
				detail: "the command gate needs the argument ticket",
				errors: [{ field: "/args/ticket", code: "missing_argument", detail: "required" }],
			}),
		);

		const result = await bus.execute(PostThing());

		expect(result).toEqual({
			ok: false,
			failure: {
				code: "missing_argument",
				title: "Unprocessable Entity",
				status: 422,
				detail: "the command gate needs the argument ticket",
				fields: [{ field: "/args/ticket", code: "missing_argument", detail: "required" }],
			},
		});
	});

	it("maps an unreachable hub to the hub_unreachable failure", async () => {
		const { bus } = busThrowing(new HubUnreachable(new TypeError("Failed to fetch")));

		const result = await bus.execute(PostThing());

		expect(result).toMatchObject({ ok: false, failure: { code: HUB_UNREACHABLE } });
	});

	it("still returns the failure but raises no notice for a quiet background read", async () => {
		const { bus, dispatched } = busThrowing(new HubUnreachable(new TypeError("Failed to fetch")));

		const result = await bus.execute(withQuietFailure(PostThing()));

		expect(result).toMatchObject({ ok: false, failure: { code: HUB_UNREACHABLE } });
		expect(dispatched).toHaveLength(0);
	});

	it("rethrows programming errors", async () => {
		const { bus, dispatched } = busThrowing(new TypeError("x is undefined"));

		await expect(bus.execute(PostThing())).rejects.toThrow("x is undefined");
		expect(dispatched).toHaveLength(0);
	});
});

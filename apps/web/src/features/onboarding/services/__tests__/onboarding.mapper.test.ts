import { describe, expect, it } from "vitest";
import type { Onboarding } from "../../types/onboarding.types";
import {
	commandsOf,
	isDone,
	nextStepOf,
	progressOf,
	stepsOf,
	stepViewModel,
} from "../onboarding.mapper";

const onboarding: Onboarding = {
	hubUrl: "https://hub.acme.test",
	clientVersion: "0.3.5",
	dismissed: false,
	done: false,
	visible: true,
	items: [
		{ key: "signed_in", required: true, done: true, commands: [] },
		{
			key: "hub_login",
			required: true,
			done: false,
			commands: [{ key: "login", command: "hub login --server https://hub.acme.test" }],
		},
		{
			key: "runner",
			required: true,
			done: false,
			commands: [
				{ key: "daemon_login", command: "hub daemon login --server https://hub.acme.test" },
				{ key: "from_the_future", command: "hub future" },
			],
		},
		{ key: "first_message", required: true, done: false, commands: [] },
		{ key: "profile", required: false, done: false, commands: [] },
		{ key: "teleport", required: false, done: false, commands: [] },
	],
};

describe("onboarding mapper", () => {
	it("splits the required steps from the extras and labels them", () => {
		const { required, more } = stepsOf(onboarding);
		expect(required.map((s) => [s.key, s.label, s.done, s.status])).toEqual([
			["signed_in", "Sign in", true, "Done"],
			["hub_login", "Install hub and sign in with it", false, "To do"],
			["runner", "Connect your machine", false, "To do"],
			["first_message", "Message your agent", false, "To do"],
		]);
		expect(more.map((s) => s.key)).toEqual(["profile", "teleport"]);
	});

	it("shows the commands the hub sent, and a key it doesn't know as it is", () => {
		const runner = stepsOf(onboarding).required.find((s) => s.key === "runner");
		expect(runner?.commands).toEqual([
			{
				key: "daemon_login",
				label: "Register this machine",
				command: "hub daemon login --server https://hub.acme.test",
			},
			{ key: "from_the_future", label: "from_the_future", command: "hub future" },
		]);
		expect(stepsOf(onboarding).more[1]).toMatchObject({ label: "teleport", hint: "" });
	});

	it("points to where a step is done in the app", () => {
		const links = Object.fromEntries(
			[...stepsOf(onboarding).required, ...stepsOf(onboarding).more].map((s) => [
				s.key,
				s.link?.href ?? null,
			]),
		);
		expect(links).toMatchObject({
			first_message: "/me",
			runner: "/sessions",
			hub_login: null,
			signed_in: null,
		});
	});

	it("opens the channels picker from the channel step, which has no page of its own", () => {
		const step = stepViewModel({ key: "channel", required: false, done: false, commands: [] });
		expect(step.action).toEqual({ id: "picker.channels", label: "Browse channels" });
		expect(step.link).toBeNull();
		expect(
			stepViewModel({ key: "invite", required: false, done: false, commands: [] }).action,
		).toBeNull();
	});

	it("counts the required steps only, and names the next one", () => {
		expect(progressOf(onboarding)).toEqual({ done: 1, total: 4 });
		expect(nextStepOf(onboarding)?.key).toBe("hub_login");
		expect(
			nextStepOf({ ...onboarding, items: onboarding.items.map((i) => ({ ...i, done: true })) }),
		).toBeNull();
	});

	it("reads one item's commands and state, and says nothing before the checklist is known", () => {
		expect(commandsOf(onboarding, "hub_login")).toHaveLength(1);
		expect(isDone(onboarding, "signed_in")).toBe(true);
		expect(isDone(onboarding, "runner")).toBe(false);
		expect(commandsOf(null, "runner")).toEqual([]);
		expect(isDone(null, "runner")).toBe(false);
	});
});

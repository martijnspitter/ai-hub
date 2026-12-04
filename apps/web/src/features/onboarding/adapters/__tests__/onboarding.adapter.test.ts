import { describe, expect, it } from "vitest";
import { toOnboarding } from "../onboarding.adapter";

describe("toOnboarding", () => {
	it("maps the API's snake_case checklist, commands included", () => {
		expect(
			toOnboarding({
				hub_url: "https://hub.acme.test",
				client_version: "0.3.5",
				dismissed: false,
				done: false,
				visible: true,
				items: [
					{
						key: "hub_login",
						required: true,
						done: false,
						commands: [{ key: "login", command: "hub login --server https://hub.acme.test" }],
					},
				],
			}),
		).toEqual({
			hubUrl: "https://hub.acme.test",
			clientVersion: "0.3.5",
			dismissed: false,
			done: false,
			visible: true,
			items: [
				{
					key: "hub_login",
					required: true,
					done: false,
					commands: [{ key: "login", command: "hub login --server https://hub.acme.test" }],
				},
			],
		});
	});
});

import { describe, expect, it } from "vitest";
import type { HubApiClient } from "@/core/adapters/hub-api.adapter";
import { type BrowserLocation, createLoginAdapter } from "../login.adapter";

function browserAt(href: string) {
	const replaced: string[] = [];
	const browser: BrowserLocation = {
		location: { href },
		history: { state: null, replaceState: (_state, _unused, url) => replaced.push(String(url)) },
	};
	return { browser, replaced };
}

const noClient = {} as HubApiClient;

describe("login adapter", () => {
	it("takes the login error from the address bar once, keeping the rest of the URL", () => {
		const { browser, replaced } = browserAt(
			"http://127.0.0.1:8080/channels?login_error=sign_in_not_allowed&x=1#top",
		);
		const adapter = createLoginAdapter(noClient, browser);

		expect(adapter.takeLoginError()).toBe("sign_in_not_allowed");
		expect(replaced).toEqual(["/channels?x=1#top"]);
	});

	it("returns null and leaves the URL alone without a login error", () => {
		const { browser, replaced } = browserAt("http://127.0.0.1:8080/");

		expect(createLoginAdapter(noClient, browser).takeLoginError()).toBeNull();
		expect(createLoginAdapter(noClient, null).takeLoginError()).toBeNull();
		expect(replaced).toEqual([]);
	});
});

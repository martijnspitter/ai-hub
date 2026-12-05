import { describe, expect, it } from "vitest";
import { createWindowAdapter } from "@/core/adapters/window.adapter";
import { createOpenLinkHandler, OpenLinkCommand } from "../open-link.command";

describe("OpenLinkCommand handler", () => {
	it("opens the url in a new tab that can't reach the app", async () => {
		const opened: string[][] = [];
		const window = createWindowAdapter((url, target, features) =>
			opened.push([url, target, features]),
		);
		const handler = createOpenLinkHandler(window);
		await handler(OpenLinkCommand({ url: "https://github.com/acme/web-app/issues/12" }), {
			dispatch: () => {},
		});
		expect(opened).toEqual([
			["https://github.com/acme/web-app/issues/12", "_blank", "noopener,noreferrer"],
		]);
	});

	it("opens nothing but a pull request, issue, comment or commit on GitHub", async () => {
		const opened: string[] = [];
		const handler = createOpenLinkHandler(createWindowAdapter((url) => opened.push(url)));
		for (const url of [
			"https://evil.test/acme/web-app/pull/12",
			"javascript:alert(1)",
			"https://github.com/acme/web-app",
		]) {
			await handler(OpenLinkCommand({ url }), { dispatch: () => {} });
		}
		expect(opened).toEqual([]);
	});
});

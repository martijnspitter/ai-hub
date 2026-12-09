import { describe, expect, it } from "vitest";
import { repoToSend } from "../send-repo.mapper";

describe("repoToSend", () => {
	it("sends only a repo that was chosen and differs from the channel's", () => {
		expect(repoToSend("github.com/acme/api", "github.com/acme/web-app")).toBe(
			"github.com/acme/api",
		);
		expect(repoToSend("github.com/acme/api", "")).toBe("github.com/acme/api");
		expect(repoToSend("github.com/acme/web-app", "github.com/acme/web-app")).toBeUndefined();
		expect(repoToSend("", "github.com/acme/web-app")).toBeUndefined();
	});
});

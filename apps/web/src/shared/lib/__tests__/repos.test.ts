import { describe, expect, it } from "vitest";
import { shortRepo } from "../repos";

describe("shortRepo", () => {
	it("drops the host of a normalised remote", () => {
		expect(shortRepo("github.com/acme/web-app")).toBe("acme/web-app");
		expect(shortRepo("gitlab.acme.test:8443/platform/infra/api")).toBe("platform/infra/api");
		expect(shortRepo("web-app")).toBe("web-app");
	});
});

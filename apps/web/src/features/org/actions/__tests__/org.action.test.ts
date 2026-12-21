import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetOrgCommand } from "../../commands/set-org.command";
import { orgActions } from "../org.action";

const [save] = orgActions;

describe("org.save", () => {
	it("saves the fields that changed against the version, with no notice for a refusal", () => {
		const command = save?.command(
			contextOf({ version: "2", name: "Acme Inc", domains: "a.test\nb.test", emails: "" }),
		);

		expect(command).toMatchObject({
			...SetOrgCommand({
				version: 2,
				change: { name: "Acme Inc", domains: ["a.test", "b.test"], emails: [] },
			}),
			meta: { quietFailure: true },
		});
	});

	it("sends nothing that wasn't given", () => {
		expect(save?.command(contextOf({ version: "0", name: "Acme" }))).toMatchObject(
			SetOrgCommand({ version: 0, change: { name: "Acme" } }),
		);
	});

	it("creates nothing without a version or without a change", () => {
		expect(save?.command(emptyActionContext)).toBeNull();
		expect(save?.command(contextOf({ name: "Acme" }))).toBeNull();
		expect(save?.command(contextOf({ version: "1" }))).toBeNull();
	});
});

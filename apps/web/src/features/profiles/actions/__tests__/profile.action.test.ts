import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetAgentProfileCommand } from "../../commands/set-agent-profile.command";
import { toProfileSaveContext } from "../../services/profiles.mapper";
import { profileActions } from "../profile.action";

const [save] = profileActions;

describe("profile.save", () => {
	it("saves the fields that changed, tags as a list", () => {
		const change = { description: "Reviews Go", tags: ["api", "go"] };

		expect(save?.command(contextOf(toProfileSaveContext(change)))).toEqual(
			SetAgentProfileCommand({ change }),
		);
	});

	it("keeps an emptied tag list", () => {
		expect(save?.command(contextOf(toProfileSaveContext({ tags: [] })))).toEqual(
			SetAgentProfileCommand({ change: { tags: [] } }),
		);
	});

	it("creates nothing when nothing changed", () => {
		expect(save?.command(emptyActionContext)).toBeNull();
	});
});

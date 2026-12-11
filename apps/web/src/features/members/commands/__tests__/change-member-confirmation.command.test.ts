import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { memberConfirmationChanged } from "../../store/members.slice";
import {
	ChangeMemberConfirmationCommand,
	changeMemberConfirmationHandler,
} from "../change-member-confirmation.command";

describe("ChangeMemberConfirmationCommand handler", () => {
	it("dispatches memberConfirmationChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = {
			scope: "s1",
			confirmation: { kind: "deactivate", id: "usr_bob", name: "Bob" },
		} as const;
		await changeMemberConfirmationHandler(ChangeMemberConfirmationCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([memberConfirmationChanged(change)]);
	});
});

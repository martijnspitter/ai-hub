import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { designViewerChanged } from "../../store/design-viewers.slice";
import {
	ChangeDesignViewerCommand,
	changeDesignViewerHandler,
} from "../change-design-viewer.command";

describe("ChangeDesignViewerCommand handler", () => {
	it("is a local command that dispatches designViewerChanged exactly once", () => {
		const payload = { scope: "s1", change: { width: "phone" as const } };
		const dispatched: UnknownAction[] = [];
		void changeDesignViewerHandler(ChangeDesignViewerCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(ChangeDesignViewerCommand(payload).kind).toBe("local");
		expect(dispatched).toEqual([designViewerChanged(payload)]);
	});
});

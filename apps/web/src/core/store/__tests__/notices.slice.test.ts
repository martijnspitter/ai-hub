import { describe, expect, it } from "vitest";
import { eventsReceived } from "../events";
import { noticeDismissed, noticeRaised, noticesReducer } from "../notices.slice";

describe("notices slice", () => {
	it("adds raised notices and removes dismissed ones", () => {
		const raised = noticeRaised({ code: "not_found", title: "Not Found" });
		let state = noticesReducer(undefined, raised);
		expect(state.items).toEqual([raised.payload]);

		state = noticesReducer(state, noticeDismissed(raised.payload.id));
		expect(state.items).toEqual([]);
	});

	it("keeps at most three notices, the newest", () => {
		let state = noticesReducer(undefined, { type: "init" });
		const raised = ["a", "b", "c", "d", "e"].map((code) => noticeRaised({ code, title: code }));
		for (const action of raised) state = noticesReducer(state, action);
		expect(state.items.map((notice) => notice.failure.code)).toEqual(["c", "d", "e"]);
	});
});

describe("the runner's answer to Watch live (#706)", () => {
	const answered = (payload: Record<string, string>) =>
		eventsReceived([
			{
				seq: 1,
				id: "evt_1",
				type: "runner.view_answered",
				occurred_at: "2026-12-12T10:30:00Z",
				payload: {
					request_id: "vwr_1",
					session_id: "ses_1",
					runner_id: "run_1",
					owner_id: "usr_1",
					...payload,
				},
			},
		] as never);

	it("shows the daemon's sentence as a confirmation when it opened the view", () => {
		const [notice] = noticesReducer(
			undefined,
			answered({ result: "opened", notice: "Opened in Rex: AI Hub" }),
		).items;
		expect(notice?.failure.title).toBe("Opened in Rex: AI Hub");
		expect(notice?.tone).toBe("success");
		expect(notice?.action).toBeUndefined();
	});

	it("shows why it failed as an error, with Copy terminal command for that session", () => {
		const [notice] = noticesReducer(
			undefined,
			answered({ result: "failed", notice: "Rex isn't running" }),
		).items;
		expect(notice?.failure.title).toBe("Rex isn't running");
		expect(notice?.tone).toBe("danger");
		expect(notice?.action).toEqual({
			label: "Copy terminal command",
			actionId: "session.copyTailCommand",
			data: { sessionId: "ses_1" },
		});
	});
});

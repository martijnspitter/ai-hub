import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createPendingAnswerTimers, undoWindowMs } from "../pending-answer-timers.adapter";

describe("pending answer timers", () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it("sends once after the undo window, not before", () => {
		const timers = createPendingAnswerTimers(null);
		const send = vi.fn();
		timers.schedule("ask_1", undoWindowMs, send);

		vi.advanceTimersByTime(undoWindowMs - 1);
		expect(send).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		vi.advanceTimersByTime(60_000);
		expect(send).toHaveBeenCalledTimes(1);
	});

	it("sends nothing after cancel", () => {
		const timers = createPendingAnswerTimers(null);
		const send = vi.fn();
		timers.schedule("ask_1", undoWindowMs, send);

		expect(timers.cancel("ask_1")).toBe(true);
		expect(timers.cancel("ask_1")).toBe(false);
		vi.advanceTimersByTime(60_000);
		expect(send).not.toHaveBeenCalled();
	});

	it("cancels the latest answer only", () => {
		const timers = createPendingAnswerTimers(null);
		const first = vi.fn();
		const second = vi.fn();
		timers.schedule("ask_1", undoWindowMs, first);
		timers.schedule("ask_2", undoWindowMs, second);

		expect(timers.cancelLatest()).toBe("ask_2");
		vi.advanceTimersByTime(undoWindowMs);
		expect(first).toHaveBeenCalledTimes(1);
		expect(second).not.toHaveBeenCalled();
		expect(timers.cancelLatest()).toBeNull();
	});

	it("flush sends at once, and only once", () => {
		const timers = createPendingAnswerTimers(null);
		const send = vi.fn();
		timers.schedule("ask_1", undoWindowMs, send);

		timers.flush("ask_1");
		vi.advanceTimersByTime(60_000);
		expect(send).toHaveBeenCalledTimes(1);
	});

	it("sends what waits when the page is hidden", () => {
		let hide: () => void = () => undefined;
		const timers = createPendingAnswerTimers({
			addEventListener: (_type, listener) => {
				hide = listener;
			},
		});
		const send = vi.fn();
		timers.schedule("ask_1", undoWindowMs, send);

		hide();
		expect(send).toHaveBeenCalledTimes(1);
	});
});

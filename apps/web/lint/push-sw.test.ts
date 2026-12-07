import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

// The service worker is a plain file in public/ (no build step), run here against a fake worker scope.
const source = readFileSync(new URL("../public/push-sw.js", import.meta.url), "utf8");

const texts = {
	title: "AI Hub",
	kinds: { mention: "You were mentioned", ask: "Someone asks you" },
	fallback: "Something new in your inbox",
};

interface FakeWindow {
	url: string;
	focused: boolean;
	visibilityState: "visible" | "hidden";
	navigated: string[];
	focus(): Promise<FakeWindow>;
	navigate(url: string): Promise<unknown>;
}

function windowAt(url: string, over: Partial<FakeWindow> = {}): FakeWindow {
	const win: FakeWindow = {
		url,
		focused: false,
		visibilityState: "hidden",
		navigated: [],
		focus: async () => win,
		navigate: async (to) => {
			win.navigated.push(to);
		},
		...over,
	};
	return win;
}

function load(windows: FakeWindow[] = []) {
	const listeners = new Map<string, (event: unknown) => void>();
	const shown: { title: string; options: Record<string, unknown> }[] = [];
	const opened: string[] = [];
	const scope = {
		location: {
			href: `https://hub.example.test/push-sw.js?t=${encodeURIComponent(JSON.stringify(texts))}`,
		},
		registration: {
			scope: "https://hub.example.test/",
			showNotification: async (title: string, options: Record<string, unknown>) => {
				shown.push({ title, options });
			},
		},
		clients: {
			matchAll: async () => windows,
			openWindow: async (url: string) => {
				opened.push(url);
			},
			claim: async () => {},
		},
		skipWaiting: async () => {},
		addEventListener: (type: string, listener: (event: unknown) => void) => {
			listeners.set(type, listener);
		},
	};
	new Function("self", source)(scope);
	const dispatch = async (type: string, event: Record<string, unknown>) => {
		let pending: Promise<unknown> = Promise.resolve();
		listeners.get(type)?.({ ...event, waitUntil: (p: Promise<unknown>) => (pending = p) });
		await pending;
	};
	return { shown, opened, dispatch };
}

const push = (data: unknown) => ({
	data: { json: () => (typeof data === "string" ? JSON.parse(data) : data) },
});

describe("push service worker", () => {
	it("shows a notification whose text is chosen by the kind, never from the payload", async () => {
		const sw = load();
		await sw.dispatch(
			"push",
			push({ v: 1, type: "inbox_item", thread_id: "msg_t1", kind: "mention", title: "ignored" }),
		);

		expect(sw.shown).toEqual([
			{
				title: "AI Hub",
				options: {
					body: "You were mentioned",
					tag: "thread:msg_t1",
					renotify: true,
					data: { threadId: "msg_t1" },
				},
			},
		]);
	});

	it("uses the fallback text for a kind it doesn't know, or one that names an inherited property", async () => {
		const sw = load();
		for (const kind of ["whatever", "constructor", 7]) {
			await sw.dispatch("push", push({ v: 1, type: "inbox_item", thread_id: "msg_t1", kind }));
		}

		expect(sw.shown.map((n) => n.options.body)).toEqual([
			"Something new in your inbox",
			"Something new in your inbox",
			"Something new in your inbox",
		]);
	});

	it("still shows something for a payload it can't read, since the browser requires a visible notification", async () => {
		const sw = load();
		await sw.dispatch("push", push("not json"));
		await sw.dispatch("push", push({ v: 2, type: "inbox_item", thread_id: "msg_t1", kind: "ask" }));

		expect(sw.shown.map((n) => [n.options.body, n.options.tag])).toEqual([
			["Something new in your inbox", "inbox"],
			["Something new in your inbox", "inbox"],
		]);
	});

	it("stays quiet while a tab of the app is visible", async () => {
		const sw = load([windowAt("https://hub.example.test/inbox", { visibilityState: "visible" })]);
		await sw.dispatch("push", push({ v: 1, type: "inbox_item", thread_id: "msg_t1", kind: "ask" }));

		expect(sw.shown).toEqual([]);
	});

	it("focuses an open tab and takes it to the thread on click", async () => {
		const background = windowAt("https://hub.example.test/inbox");
		const front = windowAt("https://hub.example.test/channels/dev", { focused: true });
		const sw = load([background, front]);
		let closed = 0;
		await sw.dispatch("notificationclick", {
			notification: { close: () => closed++, data: { threadId: "msg_t1" } },
		});

		expect(closed).toBe(1);
		expect(front.navigated).toEqual(["https://hub.example.test/threads/msg_t1"]);
		expect(background.navigated).toEqual([]);
		expect(sw.opened).toEqual([]);
	});

	it("opens a new window at the thread when no tab is open", async () => {
		const sw = load();
		await sw.dispatch("notificationclick", {
			notification: { close: () => {}, data: { threadId: "msg_t/1" } },
		});

		expect(sw.opened).toEqual(["https://hub.example.test/threads/msg_t%2F1"]);
	});

	it("opens a new window when the open tab can't be navigated, and the inbox when no thread is known", async () => {
		const stubborn = windowAt("https://hub.example.test/inbox", {
			navigate: async () => {
				throw new Error("not controlled");
			},
		});
		const sw = load([stubborn]);
		await sw.dispatch("notificationclick", {
			notification: { close: () => {}, data: { threadId: "" } },
		});

		expect(sw.opened).toEqual(["https://hub.example.test/inbox"]);
	});
});

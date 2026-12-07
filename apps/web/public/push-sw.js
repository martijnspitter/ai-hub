// AI Hub's Web Push service worker (#427, #104). Served from the web app's own origin, as a plain file: the browser
// needs it at a stable URL and it has no build step. It holds no tokens and no cookies, makes no requests and caches
// nothing: the hub pushes only a pointer, `{ v: 1, type: "inbox_item", thread_id, kind, title }`, never message
// content, so what a notification says is chosen here from `kind`.
//
// The words come from the web app, which translates them (ADR-0019) and registers this worker as
// `/push-sw.js?t=<json>`: `{ title, kinds: { <kind>: text }, fallback }`. A different language is a different URL,
// so the browser installs the new text by itself.

const texts = readTexts();

function readTexts() {
	try {
		const raw = new URL(self.location.href).searchParams.get("t");
		const parsed = raw ? JSON.parse(raw) : {};
		return {
			title: typeof parsed.title === "string" ? parsed.title : "",
			kinds: parsed.kinds && typeof parsed.kinds === "object" ? parsed.kinds : {},
			fallback: typeof parsed.fallback === "string" ? parsed.fallback : "",
		};
	} catch {
		return { title: "", kinds: {}, fallback: "" };
	}
}

/** The push as the hub sends it, or null for anything else (a different version, type or shape). */
function readPush(event) {
	try {
		const push = event.data?.json();
		if (
			push?.v === 1 &&
			push.type === "inbox_item" &&
			typeof push.thread_id === "string" &&
			push.thread_id !== ""
		) {
			return push;
		}
	} catch {
		// Not JSON: shown as the generic notification below.
	}
	return null;
}

/** The text for a kind of inbox item; an unknown kind (or one that names an inherited property) reads as the fallback. */
function textFor(kind) {
	const known = typeof kind === "string" && Object.hasOwn(texts.kinds, kind);
	const text = known ? texts.kinds[kind] : "";
	return typeof text === "string" && text !== "" ? text : texts.fallback;
}

async function onPush(event) {
	const windows = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
	// Someone is looking at the app: its own notifier and the inbox show the news.
	if (windows.some((client) => client.visibilityState === "visible")) {
		return;
	}
	const push = readPush(event);
	await self.registration.showNotification(texts.title || push?.title || "", {
		body: textFor(push?.kind),
		// One notification per thread: a second one replaces the first and sounds again.
		tag: push ? `thread:${push.thread_id}` : "inbox",
		renotify: true,
		data: { threadId: push ? push.thread_id : "" },
	});
}

async function openThread(threadId) {
	const path = threadId ? `/threads/${encodeURIComponent(threadId)}` : "/inbox";
	const url = new URL(path, self.registration.scope).href;
	const windows = await self.clients.matchAll({ type: "window", includeUncontrolled: true });
	const open = windows
		.filter((client) => client.url.startsWith(self.registration.scope))
		.sort((a, b) => Number(b.focused) - Number(a.focused))[0];
	if (open) {
		try {
			const focused = await open.focus();
			await (focused ?? open).navigate(url);
			return;
		} catch {
			// A window this worker doesn't control can't be navigated: open the thread in a new one.
		}
	}
	await self.clients.openWindow(url);
}

self.addEventListener("install", () => {
	void self.skipWaiting();
});

self.addEventListener("activate", (event) => {
	event.waitUntil(self.clients.claim());
});

self.addEventListener("push", (event) => {
	event.waitUntil(onPush(event));
});

self.addEventListener("notificationclick", (event) => {
	event.notification.close();
	event.waitUntil(openThread(event.notification.data?.threadId ?? ""));
});

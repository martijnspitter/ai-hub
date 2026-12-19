// Anchored comments in the diff view (#444, docs/design/diff-view.md §6): pick a line, a range or a hunk, `c` opens a box
// under it, "Ask my agent about this" (`⌘↵`) sends without `to` and "Comment" with `to: null` (`ask_agent_about`); the
// message shows inline under the line, with the agent's answer, live from the event stream; a comment made on another
// version shows on a newer one only where the line is the same; in the thread an anchored message shows its quote with a
// link back to the diff. The hub is mocked: its answers to `ask_agent_about` are the test's, and the messages the event
// stream brings are the ones the hub would have posted (anchor and quote derived by the hub, here from the fixtures).
import { fixtureDiffs } from "../src/features/diffs-specimens/types/diff-fixtures";
import type { components } from "../src/shared/api/schema.gen";
import { diffCard, mockDiffs } from "./diffs-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	channel,
	message,
	messagePosted,
	mockAskAgentAbout,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockPost,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type Message = components["schemas"]["Message"];
type DiffAnchor = components["schemas"]["DiffAnchor"];
type DiffQuote = components["schemas"]["DiffQuote"];

const dev = channel("dev");
const v1 = "art_fixture_small_1";
const v2 = "art_fixture_small_2";
const retryPath = "src/jobs/retry.ts";
const pageUrl = (id: string, search = "") => `/threads/msg_root/diff/${id}${search}`;

test.use({ viewport: { width: 1440, height: 900 } });

const root = (): Message => ({
	...message(
		"msg_root",
		"msg_root",
		annasAgent,
		"The retry change is in a worktree, six files.",
		"2026-12-18T10:41:00Z",
	),
	cards: [diffCard(v2)],
});

/** What the hub derives for an anchor: the anchored rows of the fixture, and one row of context each side. */
function quoteOf(diffId: string, path: string, first: number, last: number): DiffQuote {
	const file = fixtureDiffs
		.find((diff) => diff.id === diffId)
		?.content.files.find((f) => f.path === path);
	const rows = file?.hunks.flatMap((hunk) => hunk.lines) ?? [];
	const from = rows.findIndex((row) => row.n === first);
	const to = rows.findIndex((row) => row.n === last);
	return {
		path,
		lines: rows.slice(Math.max(from - 1, 0), to + 2).map((row, index, all) => ({
			t: row.t,
			...(row.o !== undefined ? { o: row.o } : {}),
			...(row.n !== undefined ? { n: row.n } : {}),
			...(row.s !== undefined ? { s: row.s } : {}),
			...(index === 0 && from > 0 ? { context: true } : {}),
			...(index === all.length - 1 && to + 1 < rows.length ? { context: true } : {}),
		})),
	};
}

/** A comment as the hub posts it: the text, the anchor, and the quote it derived. */
function comment(
	id: string,
	author: Message["author"],
	body: string,
	at: string,
	place: { diffId?: string; first: number; last?: number },
): Message {
	const diffId = place.diffId ?? v2;
	const last = place.last ?? place.first;
	const anchor: DiffAnchor = {
		kind: "diff",
		diff_id: diffId,
		path: retryPath,
		side: "new",
		line: place.first,
		end_line: last,
	};
	return {
		...message(id, "msg_root", author, body, at),
		anchor,
		quote: quoteOf(diffId, retryPath, place.first, last),
	};
}

async function openDiff(page: Page, messages: readonly Message[] = [], id = v2) {
	const live = await mockLiveEventStream(page);
	await mockThread(page, thread(root(), messages.length, "2026-12-18T10:41:00Z"), [
		root(),
		...messages,
	]);
	await page.goto(pageUrl(id, `?file=${encodeURIComponent(retryPath)}`));
	await expect(file(page).locator("table")).toBeVisible();
	await expect(page.locator('table[data-highlighted="false"]')).toHaveCount(0);
	return live;
}

test.beforeEach(async ({ page }) => {
	await mockDiffs(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
	await mockInbox(page, []);
	await mockMarkThreadRead(page);
});

const file = (page: Page) => page.locator(`[data-diff-file="${retryPath}"]`);
const pick = (page: Page, line: number, side = "after") =>
	file(page).getByRole("button", { name: `Select line ${line} (${side}) to comment on` });
const box = (page: Page) =>
	page.getByRole("region", { name: /^(Line|Lines|Hunk) .* of src\/jobs\/retry.ts$/ });
const field = (page: Page) => page.getByRole("textbox", { name: "Your comment" });

test("picking a line and pressing c opens a box under it; Comment posts a plain comment with `to: null`", async ({
	page,
}) => {
	const asked = await mockAskAgentAbout(page);
	const live = await openDiff(page);

	// `c` with nothing picked does nothing.
	await page.keyboard.press("c");
	await expect(box(page)).toHaveCount(0);

	await pick(page, 9).click();
	await expect(pick(page, 9)).toHaveAttribute("aria-pressed", "true");
	await page.keyboard.press("c");
	await expect(box(page)).toHaveAccessibleName("Line 9 of src/jobs/retry.ts");
	// The box sits right under the picked line.
	await expect(file(page).locator('tr[data-selected="true"] + tr[data-diff-below]')).toHaveCount(1);
	await expect(field(page)).toBeFocused();

	// A plain comment needs words.
	const comment_ = page.getByRole("button", { name: "Comment", exact: true });
	await expect(comment_).toBeDisabled();
	await field(page).fill("Why is the delay capped here?");
	await comment_.click();

	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]?.postDataJSON()).toEqual({
		subject: { kind: "diff", diff_id: v2, path: retryPath, side: "new", line: 9, end_line: 9 },
		body: "Why is the delay capped here?",
		to: null,
		thread_id: "msg_root",
	});
	await expect(box(page)).toHaveCount(0);

	// The message arrives as an event and sits under the line, with its author.
	live.publish(
		messagePosted(
			1,
			comment("msg_c1", anna, "Why is the delay capped here?", "2026-12-18T10:50:00Z", {
				first: 9,
			}),
		),
	);
	const thread_ = page.getByRole("region", { name: "Comments on Line 9" });
	await expect(thread_).toContainText("Anna");
	await expect(thread_).toContainText("Why is the delay capped here?");
});

test("⌘↵ asks your own agent about a range with no `to`, and the agent's answer shows under the same lines", async ({
	page,
}) => {
	const asked = await mockAskAgentAbout(page);
	const live = await openDiff(page);

	await pick(page, 9).click();
	await pick(page, 11).click({ modifiers: ["Shift"] });
	await expect(pick(page, 10)).toHaveAttribute("aria-pressed", "true");
	await expect(pick(page, 12)).toHaveAttribute("aria-pressed", "false");
	await expect(file(page).locator('[data-selected="true"]')).toHaveCount(3);
	await page.keyboard.press("c");
	await expect(box(page)).toHaveAccessibleName("Lines 9–11 of src/jobs/retry.ts");
	await field(page).fill("Why no cap on the jitter?");
	await page.keyboard.press("Control+Enter");

	await expect.poll(() => asked.length).toBe(1);
	const sent = asked[0]?.postDataJSON() as Record<string, unknown>;
	expect(sent).toEqual({
		subject: { kind: "diff", diff_id: v2, path: retryPath, side: "new", line: 9, end_line: 11 },
		body: "Why no cap on the jitter?",
		thread_id: "msg_root",
	});
	// Left out is your own agent; `null` would be a plain comment.
	expect("to" in sent).toBe(false);
	await expect(box(page)).toHaveCount(0);

	// The question, then the agent's answer with the same anchor: one thread under the last line of the range.
	live.publish(
		messagePosted(
			1,
			comment("msg_q", anna, "@anna/agent Why no cap on the jitter?", "2026-12-18T10:50:00Z", {
				first: 9,
				last: 11,
			}),
		),
	);
	const comments = page.getByRole("region", { name: "Comments on Lines 9–11" });
	await expect(comments).toContainText("Why no cap on the jitter?");
	live.publish(
		messagePosted(
			2,
			comment(
				"msg_a",
				annasAgent,
				"The jitter is derived from the job id, so it is bounded by the delay.",
				"2026-12-18T10:51:00Z",
				{ first: 9, last: 11 },
			),
		),
	);
	await expect(comments.getByRole("article")).toHaveCount(2);
	await expect(comments.getByRole("article").nth(1)).toContainText("Anna's agent");
	await expect(comments.getByRole("article").nth(1)).toContainText("agent");
	await expect(comments.getByRole("article").nth(1)).toContainText("bounded by the delay");
	// One thread, under the range's last row.
	await expect(page.getByRole("region", { name: /^Comments on / })).toHaveCount(1);
	await page.screenshot({ path: screenshotPath("444-inline-thread.png") });
});

test("with a box open, ⌘↵ and Esc in the thread's composer are the composer's; in the box they are the box's", async ({
	page,
}) => {
	const asked = await mockAskAgentAbout(page);
	const replies = await mockPost(page, "/v1/threads/msg_root/replies", ({ body }) =>
		message("msg_reply", "msg_root", anna, body, "2026-12-18T10:52:00Z"),
	);
	await mockLiveEventStream(page);
	await mockChannelThreads(page, dev, [thread(root(), 0, "2026-12-18T10:41:00Z")]);
	await mockThread(page, thread(root(), 0, "2026-12-18T10:41:00Z"), [root()]);
	await page.goto(
		`/channels/dev/threads/msg_root?panel=diff%3A${v2}&file=${encodeURIComponent(retryPath)}`,
	);
	await expect(file(page).locator("table")).toBeVisible();

	await pick(page, 9).click();
	await page.keyboard.press("c");
	await expect(field(page)).toBeFocused();
	// The box stays empty: asking from it now would post "Please explain this." to the agent.
	const composer = page.getByRole("combobox", { name: "Reply in thread" });
	await composer.click();
	await composer.pressSequentially("Looks fine to me");

	// Esc in the composer is not the diff's: the pick and the box stay.
	await composer.press("Escape");
	await expect(box(page)).toBeVisible();
	await expect(pick(page, 9)).toHaveAttribute("aria-pressed", "true");

	await composer.press("ControlOrMeta+Enter");
	await expect.poll(() => replies.length).toBe(1);
	expect(replies[0]?.postDataJSON()).toMatchObject({ body: "Looks fine to me" });
	await expect(composer).toHaveValue("");
	expect(asked).toHaveLength(0);
	await expect(box(page)).toBeVisible();
	await expect(field(page)).toHaveValue("");

	// In the box, ⌘↵ asks the agent, as before.
	await field(page).click();
	await page.keyboard.press("ControlOrMeta+Enter");
	await expect.poll(() => asked.length).toBe(1);
	expect(replies).toHaveLength(1);
	await expect(box(page)).toHaveCount(0);
});

test("asking about a hunk anchors to its numbers; no words asks the agent to explain", async ({
	page,
}) => {
	const asked = await mockAskAgentAbout(page);
	await openDiff(page);

	await file(page)
		.getByRole("button", { name: /^Select the hunk .* to comment on$/ })
		.click();
	await page.keyboard.press("c");
	await expect(box(page)).toHaveAccessibleName("Hunk −0,0 +1,12 of src/jobs/retry.ts");
	await page.getByRole("button", { name: "Ask my agent about this" }).click();

	await expect.poll(() => asked.length).toBe(1);
	expect(asked[0]?.postDataJSON()).toEqual({
		subject: { kind: "diff", diff_id: v2, path: retryPath, hunk: "-0,0+1,12" },
		thread_id: "msg_root",
	});
});

test("Esc gives the pick up without leaving the diff, and the hub's refusal shows in the box with its hint", async ({
	page,
}) => {
	await mockAskAgentAbout(page, () => ({
		status: 422,
		problem: {
			type: "about:blank",
			title: "Anchor refused",
			status: 422,
			code: "anchor_line_not_in_diff",
			hint: "Anchor a line the diff shows.",
		},
	}));
	await openDiff(page);

	await pick(page, 4).click();
	await page.keyboard.press("Escape");
	await expect(pick(page, 4)).toHaveAttribute("aria-pressed", "false");
	await expect(page).toHaveURL(new RegExp(`/diff/${v2}`));

	await pick(page, 4).click();
	await page.keyboard.press("c");
	await field(page).fill("Hmm");
	await page.keyboard.press("Control+Enter");
	await expect(box(page).getByRole("alert")).toContainText(
		"The diff doesn't show that line. Anchor a line the diff shows.",
	);
	// What was written is still there, to try again.
	await expect(field(page)).toHaveValue("Hmm");
	await page.screenshot({ path: screenshotPath("444-comment-box-refused.png") });

	// Esc while writing gives it all up (the box is where the keys are), and the diff stays.
	await page.keyboard.press("Escape");
	await expect(box(page)).toHaveCount(0);
	await expect(page).toHaveURL(new RegExp(`/diff/${v2}`));
});

test("a comment made on v1 shows on v2 as '1 comment on v1' where the line is the same, and stays on v1", async ({
	page,
}) => {
	const onV1 = comment("msg_old", anna, "Is 30s too long?", "2026-12-18T10:45:00Z", {
		diffId: v1,
		first: 9,
	});
	await openDiff(page, [onV1], v2);

	// The line is the same in v2: a note under it, linking to the version it was made on, not the comment itself.
	await expect(page.getByRole("region", { name: /^Comments on / })).toHaveCount(0);
	const older = file(page).getByRole("link", { name: "1 comment on v1" });
	await expect(older).toBeVisible();
	await older.click();
	await expect(page).toHaveURL(new RegExp(`/diff/${v1}.*line=R9`));
	await expect(page.getByRole("region", { name: "Comments on Line 9" })).toContainText(
		"Is 30s too long?",
	);
});

test("in the thread an anchored message shows its quote above the text, with a link that opens the diff at the line", async ({
	page,
}) => {
	const question = comment("msg_q", anna, "Why is the delay capped here?", "2026-12-18T10:50:00Z", {
		first: 9,
		last: 10,
	});
	await mockLiveEventStream(page);
	await mockChannelThreads(page, dev, [thread(root(), 1, question.created_at)]);
	await mockThread(page, thread(root(), 1, question.created_at), [root(), question]);
	await page.goto("/channels/dev/threads/msg_root");

	const quote = page.getByRole("figure", { name: "Quote from src/jobs/retry.ts, Lines 9–10" });
	await expect(quote).toContainText("src/jobs/retry.ts");
	await expect(quote.locator('[data-quote-row="added"]')).toHaveCount(2);
	await expect(quote).toContainText("const delay = Math.min(base * 2 ** attempt, MAX_DELAY_MS);");
	// The rows around the anchor are in the quote the hub sent, and not shown here.
	await expect(quote.locator("tr")).toHaveCount(2);
	await expect(page.getByRole("article").filter({ has: quote })).toContainText(
		"Why is the delay capped here?",
	);
	await page.screenshot({ path: screenshotPath("444-thread-quote.png") });

	await quote.getByRole("link", { name: "Open in the diff" }).click();
	await expect(page).toHaveURL(/panel=diff(%3A|:)art_fixture_small_2/);
	await expect(page).toHaveURL(/line=R9/);
	await expect(page.getByRole("complementary", { name: "Diff" })).toBeVisible();
	await expect(page.locator('[data-diff-hunk="current"]')).toBeVisible();
});

test("a row the hub withheld is not shown in the quote, and says so", async ({ page }) => {
	const question = comment("msg_q", anna, "What is this?", "2026-12-18T10:50:00Z", { first: 9 });
	const withheld: Message = {
		...question,
		quote: {
			path: retryPath,
			lines: [{ t: "+", n: 9, withheld: true }],
			truncated: true,
		},
	};
	await mockLiveEventStream(page);
	await mockChannelThreads(page, dev, [thread(root(), 1, question.created_at)]);
	await mockThread(page, thread(root(), 1, question.created_at), [root(), withheld]);
	await page.goto("/channels/dev/threads/msg_root");

	const quote = page.getByRole("figure", { name: "Quote from src/jobs/retry.ts, Line 9" });
	await expect(quote).toContainText("(not shown)");
	await expect(quote).toContainText("Some rows are not shown");
	await expect(quote).toContainText("The quote is cut short.");
});

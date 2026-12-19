import { describe, expect, it } from "vitest";
import { toCardViewModels } from "../card.mapper";

describe("toCardViewModels", () => {
	it("draws facts@1 with its title, rows and http(s) links", () => {
		const cards = toCardViewModels([
			{
				type: "facts",
				version: 1,
				data: {
					title: "Pull request",
					rows: [
						{ label: "PR", value: "#42", link: "https://github.com/acme/web-app/pull/42" },
						{ label: "Script", value: "x", link: "javascript:alert(1)" },
					],
				},
			},
		]);
		expect(cards).toEqual([
			{
				kind: "facts@1",
				key: "0",
				title: "Pull request",
				rows: [
					{ key: "0", label: "PR", value: "#42", link: "https://github.com/acme/web-app/pull/42" },
					{ key: "1", label: "Script", value: "x", link: null },
				],
			},
		]);
	});

	it("draws a retired status@1 as one line that leads to the Overview, whatever it carries (#548, #600)", () => {
		const data = { title: "#302", state: "working", goal: "Show where a thread stands" };
		const href = "/channels/dev/threads/msg_1?panel=overview";
		expect(toCardViewModels([{ type: "status", version: 1, data }], undefined, href)).toEqual([
			{ kind: "status@1", key: "0", overviewHref: href },
		]);
		expect(toCardViewModels([{ type: "status", version: 1, data: null }])).toEqual([
			{ kind: "status@1", key: "0", overviewHref: null },
		]);
	});

	it("draws link@1, table@1 and chart@1 (#89)", () => {
		const cards = toCardViewModels([
			{
				type: "link",
				version: 1,
				data: {
					kind: "pull_request",
					title: "agent CLI",
					url: "https://github.com/acme/web-app/pull/42",
					state: "merged",
					repo: "acme/web-app",
					number: 42,
				},
			},
			{
				type: "table",
				version: 1,
				data: { columns: ["Test", "Time"], rows: [["TestRebuild", "4.2s"]] },
			},
			{
				type: "chart",
				version: 1,
				data: { summary: "Faster builds.", spec: { mark: "bar" } },
			},
		]);
		expect(cards).toEqual([
			{
				kind: "link@1",
				key: "0",
				linkKind: "Pull request",
				where: "acme/web-app#42",
				title: "agent CLI",
				url: "https://github.com/acme/web-app/pull/42",
				state: { label: "Merged", tone: "success" },
			},
			{
				kind: "table@1",
				key: "1",
				caption: null,
				columns: ["Test", "Time"],
				rows: [{ key: "0", cells: ["TestRebuild", "4.2s"] }],
			},
			{ kind: "chart@1", key: "2", title: null, summary: "Faster builds.", spec: '{"mark":"bar"}' },
		]);
	});

	it("leaves out link, table and chart cards of the wrong shape", () => {
		expect(
			toCardViewModels([
				{ type: "link", version: 1, data: { kind: "branch", title: "x", url: "https://e.test" } },
				{
					type: "link",
					version: 1,
					data: { kind: "issue", title: "x", url: "javascript:alert(1)" },
				},
				{ type: "table", version: 1, data: { columns: ["a"], rows: [[1]] } },
				{ type: "chart", version: 1, data: { summary: "s", spec: "not a spec" } },
			]),
		).toEqual([]);
	});

	it("leaves out types it doesn't know and data of the wrong shape: the body stands for them", () => {
		expect(
			toCardViewModels([
				{ type: "progress", version: 1, data: { state: "running" } },
				{ type: "facts", version: 2, data: { rows: [] } },
				{ type: "facts", version: 1, data: { rows: [{ label: "a", value: 3 }] } },
				{ type: "facts", version: 1, data: null },
			]),
		).toEqual([]);
		expect(toCardViewModels(undefined)).toEqual([]);
	});
	it("draws a link card whose state it doesn't know without the state (#241)", () => {
		const [card] = toCardViewModels([
			{
				type: "link",
				version: 1,
				data: {
					kind: "pull_request",
					title: "Fix",
					url: "https://acme.test/pr/1",
					state: "on_hold",
				},
			},
		]);
		expect(card).toMatchObject({ kind: "link@1", state: null });
	});
	describe("approval@1 (#90)", () => {
		const anna = { id: "usr_anna", handle: "anna", display_name: "Anna" };
		const agent = { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" };
		const approval = (data: Record<string, unknown>) => [
			{
				type: "approval",
				version: 1,
				data: {
					ask_id: "ask_1",
					kind: "approve",
					state: "open",
					consequence: "Deploys v2.",
					asked_by: agent,
					asked_for: [anna],
					options: [{ answer: "approve", confirm: true }, { answer: "deny" }],
					...data,
				},
			},
		];

		it("gives the card its context when the asker handed one over, open or folded (#621)", () => {
			const base = { meId: "usr_anna", confirming: null, pending: {}, notes: {}, narrow: false };
			const details = {
				ask_1: {
					context: "Why.",
					analyses: [{ option: "approve", analysis: "Do it." }],
					recommendation: "Approve.",
					noCodeReason: null,
				},
			};
			const [folded] = toCardViewModels(approval({}), { ...base, details, expanded: {} });
			const [open] = toCardViewModels(approval({}), {
				...base,
				details,
				expanded: { ask_1: true },
				narrow: true,
			});
			const [plain] = toCardViewModels(approval({}), { ...base, details: {}, expanded: {} });
			expect(folded).toMatchObject({
				askContext: { askId: "ask_1", expanded: false, sheet: false, recommendation: "Approve." },
			});
			expect(open).toMatchObject({
				askContext: { expanded: true, sheet: true, options: [{ label: "Approve" }] },
			});
			expect(plain).toMatchObject({ askContext: null });
		});

		it("gives the people asked buttons while it is open; an irreversible answer is marked", () => {
			const [card] = toCardViewModels(approval({}), {
				meId: "usr_anna",
				confirming: null,
				pending: {},
				notes: {},
				details: {},
				expanded: {},
				narrow: false,
			});
			expect(card).toMatchObject({
				kind: "approval@1",
				askId: "ask_1",
				state: { label: "Waiting for an answer", tone: "accent" },
				asked: "Anna's agent asks Anna",
				consequence: "Anna's agent says: Deploys v2.",
				options: [
					{ answer: "approve", label: "Approve", variant: "primary", confirm: true },
					{ answer: "deny", label: "Deny", variant: "secondary", confirm: false },
				],
				status: "Waiting for Anna",
				confirming: null,
			});
		});

		it("gives nobody else buttons, and asks you to confirm an answer that can't be undone", () => {
			const [other] = toCardViewModels(approval({}), {
				meId: "usr_bob",
				confirming: null,
				pending: {},
				notes: {},
				details: {},
				expanded: {},
				narrow: false,
			});
			expect(other).toMatchObject({ options: [], confirming: null });
			const [confirming] = toCardViewModels(approval({}), {
				meId: "usr_anna",
				confirming: { askId: "ask_1", answer: "approve" },
				pending: {},
				notes: {},
				details: {},
				expanded: {},
				narrow: false,
			});
			expect(confirming).toMatchObject({ confirming: "“Approve” can't be undone. Answer it?" });
		});

		it("shows the answer once answered, and that nobody answered once expired, without buttons", () => {
			const [answered] = toCardViewModels(
				approval({
					state: "answered",
					answer: "deny",
					answered_by: anna,
					answered_at: "2026-12-01T10:40:00Z",
				}),
				{
					meId: "usr_anna",
					confirming: null,
					pending: {},
					notes: {},
					details: {},
					expanded: {},
					narrow: false,
				},
			);
			expect(answered).toMatchObject({
				state: { label: "Denied", tone: "danger" },
				options: [],
			});
			expect((answered as { status: string }).status).toMatch(/^Denied by Anna · /);
			const [expired] = toCardViewModels(approval({ state: "expired" }), {
				meId: "usr_anna",
				confirming: null,
				pending: {},
				notes: {},
				details: {},
				expanded: {},
				narrow: false,
			});
			expect(expired).toMatchObject({
				state: { label: "Expired" },
				status: "Expired without an answer",
			});
		});

		it("shows a wake-up's consequence as the hub's, a choice's options as they are, and leaves bad data out", () => {
			const [wake] = toCardViewModels(approval({ kind: "wake", consequence: "It wakes up." }));
			expect(wake).toMatchObject({ consequence: "What happens: It wakes up.", options: [] });
			const [choice] = toCardViewModels(
				approval({
					kind: "choice",
					consequence: undefined,
					options: [{ answer: "deny" }, { answer: "b" }],
				}),
				{
					meId: "usr_anna",
					confirming: null,
					pending: {},
					notes: {},
					details: {},
					expanded: {},
					narrow: false,
				},
			);
			expect(choice).toMatchObject({
				consequence: null,
				options: [{ label: "deny" }, { label: "b" }],
			});
			expect(toCardViewModels(approval({ state: "cancelled" }))).toEqual([]);
		});
	});
	describe("approval@1 note (#406)", () => {
		const anna = { id: "usr_anna", handle: "anna", display_name: "Anna" };
		const agent = { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" };
		const askCard = (kind: string, state = "open", more: Record<string, unknown> = {}) => [
			{
				type: "approval",
				version: 1,
				data: {
					ask_id: "ask_1",
					kind,
					state,
					asked_by: agent,
					asked_for: [anna],
					options: [{ answer: "approve" }, { answer: "deny" }],
					...more,
				},
			},
		];
		const context = (pending: Record<string, string> = {}, text = "") => ({
			meId: "usr_anna",
			confirming: null,
			pending,
			notes: text ? { ask_1: { open: true, text } } : {},
			details: {},
			expanded: {},
			narrow: false,
		});

		it("is offered to you on an open approve or choice ask, closed until you add one", () => {
			for (const kind of ["approve", "choice"]) {
				const [card] = toCardViewModels(askCard(kind), context());
				expect(card).toMatchObject({ note: { open: false, text: "", maxLength: 4000 } });
			}
		});

		it("shows what you typed", () => {
			const [card] = toCardViewModels(askCard("approve"), context({}, "Keep it a week."));
			expect(card).toMatchObject({ note: { open: true, text: "Keep it a week." } });
		});

		it("is not offered on a wake ask, to others, once answered or while an answer is on its way", () => {
			expect(toCardViewModels(askCard("wake"), context())[0]).toMatchObject({ note: null });
			expect(
				toCardViewModels(askCard("approve"), { ...context(), meId: "usr_bob" })[0],
			).toMatchObject({ note: null });
			expect(toCardViewModels(askCard("approve", "expired"), context())[0]).toMatchObject({
				note: null,
			});
			expect(toCardViewModels(askCard("approve"), context({ ask_1: "approve" }))[0]).toMatchObject({
				note: null,
			});
		});

		it("shows the note an answer came with on the answered card, to everyone who sees it (#734)", () => {
			const answered = askCard("choice", "answered", {
				answer: "B",
				answered_by: anna,
				answered_at: "2026-12-14T11:42:00Z",
			});
			const answerNotes = { ask_1: "but then also a couple more commands" };
			const [card] = toCardViewModels(answered, { ...context(), answerNotes });
			expect(card).toMatchObject({
				answerNote: "but then also a couple more commands",
				note: null,
				options: [],
			});
			expect(
				toCardViewModels(answered, { ...context(), meId: "usr_bob", answerNotes })[0],
			).toMatchObject({ answerNote: "but then also a couple more commands" });
			expect(toCardViewModels(answered, context())[0]).toMatchObject({ answerNote: null });
		});

		it("shows no answer note while the ask is open, even with your answer on its way", () => {
			const answerNotes = { ask_1: "a note" };
			expect(
				toCardViewModels(askCard("approve"), { ...context({ ask_1: "approve" }), answerNotes })[0],
			).toMatchObject({ answerNote: null });
		});
	});
	describe("handoff@1 (#187)", () => {
		const anna = { id: "usr_anna", handle: "anna", display_name: "Anna" };
		const bobsAgent = { id: "agt_bob", handle: "bob/agent", display_name: "Bob's agent" };
		const handoff = (data: Record<string, unknown>) => [
			{
				type: "handoff",
				version: 1,
				data: {
					handoff_id: "hnd_1",
					state: "requested",
					what: "Add the retry column to the invoices API.",
					repo: "github.com/acme/api",
					requester: anna,
					agent: bobsAgent,
					...data,
				},
			},
		];
		const stepsOf = (card: unknown) =>
			(card as { steps: { label: string; status: string }[] }).steps.map(
				(s) => `${s.label}:${s.status}`,
			);

		it("shows who asked which agent, the work and the repo, with the state and its steps", () => {
			const [card] = toCardViewModels(handoff({}));
			expect(card).toMatchObject({
				kind: "handoff@1",
				handoffId: "hnd_1",
				state: { label: "Waiting for the owner", tone: "accent" },
				title: "Anna asks Bob's agent",
				what: "Add the retry column to the invoices API.",
				repo: "Repo: github.com/acme/api",
				mode: null,
				summary: null,
				pullRequest: null,
			});
			expect(stepsOf(card)).toEqual([
				"Requested:current",
				"Accepted:pending",
				"Working:pending",
				"Done:pending",
			]);
		});

		it("moves on in place: accepted (as work or talk only), working, done with its pull request", () => {
			const [talk] = toCardViewModels(handoff({ state: "accepted", mode: "talk" }));
			expect(talk).toMatchObject({
				state: { label: "Accepted", tone: "accent" },
				mode: "Plan first: talk only",
			});
			expect(stepsOf(talk)).toEqual([
				"Requested:done",
				"Accepted:current",
				"Working:pending",
				"Done:pending",
			]);
			const [working] = toCardViewModels(handoff({ state: "working", mode: "work" }));
			expect(working).toMatchObject({ state: { label: "Working", tone: "accent" }, mode: "Work" });
			expect(stepsOf(working)).toEqual([
				"Requested:done",
				"Accepted:done",
				"Working:current",
				"Done:pending",
			]);
			const [done] = toCardViewModels(
				handoff({
					state: "done",
					mode: "work",
					pr_url: "https://github.com/acme/api/pull/9",
					summary: "Added a limiter.",
				}),
			);
			expect(done).toMatchObject({
				state: { label: "Done", tone: "success" },
				summary: "Added a limiter.",
				pullRequest: "https://github.com/acme/api/pull/9",
			});
			expect(stepsOf(done)).toEqual([
				"Requested:done",
				"Accepted:done",
				"Working:done",
				"Done:done",
			]);
		});

		it("shows declined and failed as the last step", () => {
			const [declined] = toCardViewModels(handoff({ state: "declined" }));
			expect(declined).toMatchObject({ state: { label: "Declined", tone: "danger" } });
			expect(stepsOf(declined)).toEqual(["Requested:done", "Declined:failed"]);
			const [failed] = toCardViewModels(handoff({ state: "failed", mode: "work", summary: "No." }));
			expect(failed).toMatchObject({ state: { label: "Failed", tone: "danger" } });
			expect(stepsOf(failed)).toEqual([
				"Requested:done",
				"Accepted:done",
				"Working:done",
				"Failed:failed",
			]);
		});

		it("links the pull request only when it is http(s), and leaves bad data out", () => {
			for (const url of [
				"javascript:alert(1)",
				"data:text/html,x",
				"ftp://x/y",
				"//evil.test/x",
				"not a url",
			]) {
				const [card] = toCardViewModels(handoff({ state: "done", pr_url: url }));
				expect(card).toMatchObject({ pullRequest: null });
			}
			expect(toCardViewModels(handoff({ state: "paused" }))).toEqual([]);
			expect(toCardViewModels(handoff({ requester: null }))).toEqual([]);
			expect(toCardViewModels(handoff({ what: 3 }))).toEqual([]);
		});
	});

	describe("external_event@1 (#636)", () => {
		const data = {
			source: "github",
			kind: "pull_request",
			repo: "acme/web-app",
			number: 812,
			change: "merged",
			state: "merged",
			title: "Fix the login redirect",
			url: "https://github.com/acme/web-app/pull/812",
		};
		const draw = (over: Record<string, unknown> = {}) =>
			toCardViewModels([{ type: "external_event", version: 1, data: { ...data, ...over } }]);

		const pullTag = (state: Record<string, unknown>, ci: unknown = null) => ({
			url: "https://github.com/acme/web-app/pull/812",
			reference: expect.objectContaining({ kind: "pull", key: "acme/web-app#812" }),
			view: {
				kind: "pull",
				kindLabel: "Pull request",
				provider: "github",
				providerLabel: "GitHub",
				label: { repo: "web-app", number: "#812" },
				name: "acme/web-app#812 Fix the login redirect, pull request on GitHub",
				title: "Fix the login redirect",
				state,
				ci,
			},
		});

		it("draws an event line marked with its source, and the item as one reference tag (#729)", () => {
			expect(draw()).toEqual([
				{
					kind: "external_event@1",
					key: "0",
					source: "GitHub",
					icon: "pullRequest",
					comment: null,
					line: "GitHub · merged",
					tag: pullTag({ label: "Merged", tone: "accent", icon: "pullRequestMerged" }),
					// The title is in the tag (#835), not a line under the entry.
					title: null,
					withheld: null,
					url: "https://github.com/acme/web-app/pull/812",
				},
			]);
		});

		it("draws a GitHub issue as a rail with the check once closed", () => {
			expect(
				draw({ kind: "issue", number: 7, state: "closed", change: "closed", url: undefined }),
			).toMatchObject([
				{
					icon: "issue",
					line: "GitHub · closed",
					tag: {
						url: null,
						reference: null,
						view: {
							kind: "issue",
							label: { repo: "", number: "#7" },
							name: "acme/web-app#7 Fix the login redirect, issue on GitHub",
							title: "Fix the login redirect",
							state: { label: "Closed", tone: "neutral", icon: "done" },
						},
					},
				},
			]);
		});

		it("says a title that held a secret was withheld, and keeps a change a newer hub adds as it came", () => {
			expect(draw({ title: undefined, title_withheld: true, change: "locked" })).toMatchObject([
				{
					line: "GitHub · locked",
					title: null,
					tag: { view: { title: null, name: "acme/web-app#812, pull request on GitHub" } },
					withheld: "withheld: secret detected",
				},
			]);
		});

		it("links only to an http(s) page, and leaves out a card of a shape it doesn't know", () => {
			expect(draw({ url: "javascript:alert(1)" })).toMatchObject([
				{ url: null, tag: { url: null, reference: null } },
			]);
			expect(draw({ source: "gitlab" })).toEqual([]);
			expect(draw({ state: "queued" })).toEqual([]);
		});

		describe("a finished CI (#646)", () => {
			const ci = (change: string, body: string) =>
				toCardViewModels(
					[{ type: "external_event", version: 1, data: { ...data, change, state: "open" } }],
					undefined,
					null,
					body,
				);
			const open = { label: "Open", tone: "success", icon: "pullRequest" };

			it("says it finished, and the tag how it came out with the counts of the notice", () => {
				expect(
					ci("CI failed", "CI failed on acme/web-app#812: 2 of 5 checks failed"),
				).toMatchObject([
					{
						line: "GitHub · CI failed",
						tag: pullTag(open, { status: "failed", label: "2 of 5 checks failed", short: "2/5" }),
					},
				]);
				expect(ci("CI passed", "CI passed on acme/web-app#812: 5 checks")).toMatchObject([
					{
						line: "GitHub · CI passed",
						tag: pullTag(open, { status: "passed", label: "5 checks passed", short: "CI" }),
					},
				]);
			});

			it("leaves the counts out when the notice has none", () => {
				expect(ci("CI failed", "")).toMatchObject([
					{ tag: { view: { ci: { status: "failed", label: "CI failed", short: "CI" } } } },
				]);
				expect(ci("CI passed", "CI passed on acme/web-app#812")).toMatchObject([
					{ tag: { view: { ci: { status: "passed", label: "CI passed", short: "CI" } } } },
				]);
			});
		});

		describe("from Linear (#643)", () => {
			const linear = {
				source: "linear",
				kind: "issue",
				repo: "ENG",
				number: 1234,
				change: "In progress",
				status: "In progress",
				state: "open",
				title: "Fix the login redirect",
				url: "https://linear.app/acme/issue/ENG-1234/fix-the-login-redirect",
			};

			it("draws a status change with the team's own word in its tag, a rail like a GitHub issue's", () => {
				expect(draw(linear)).toEqual([
					{
						kind: "external_event@1",
						key: "0",
						source: "Linear",
						icon: "issue",
						line: "Linear · moved to",
						tag: {
							url: linear.url,
							reference: expect.objectContaining({ kind: "linear", key: "linear:ENG-1234" }),
							view: {
								kind: "issue",
								kindLabel: "Linear issue",
								provider: "linear",
								providerLabel: "Linear",
								label: { repo: "", number: "ENG-1234" },
								name: "ENG-1234 Fix the login redirect, issue on Linear",
								title: "Fix the login redirect",
								state: { label: "In progress", tone: "accent", icon: "issue" },
								ci: null,
							},
						},
						comment: null,
						title: null,
						withheld: null,
						url: linear.url,
					},
				]);
				expect(draw({ ...linear, change: "Done", status: "Done", state: "closed" })).toMatchObject([
					{
						line: "Linear · moved to",
						tag: { view: { state: { label: "Done", tone: "neutral", icon: "done" } } },
					},
				]);
			});

			it("draws a comment with its author and its text in full, and no tag", () => {
				expect(
					draw({
						...linear,
						change: "commented",
						status: undefined,
						comment_id: "c1",
						author: "anna",
						body: "Looks good.\nShip it.",
						edited: true,
					}),
				).toMatchObject([
					{
						line: "Linear · anna commented on ENG-1234",
						tag: null,
						// A comment has no tag, so its issue's title stays a line under it.
						title: "Fix the login redirect",
						comment: { body: "Looks good.\nShip it.", withheld: null, edited: "(edited)" },
					},
				]);
			});

			it("says a comment that held a secret was withheld, never what it held", () => {
				expect(
					draw({ ...linear, change: "commented", comment_id: "c1", body_withheld: true }),
				).toMatchObject([
					{
						line: "Linear · comment on ENG-1234",
						comment: { body: null, withheld: "withheld: secret detected", edited: null },
					},
				]);
			});
		});
	});

	it("leaves a command's result card to its message (#752): drawn from the message's id, the body standing in", () => {
		const cards = [{ type: "command_result", version: 1, data: { frame: {} } }];
		expect(toCardViewModels(cards, undefined, null, "Looks fine.", "msg_r")).toEqual([
			{ kind: "command_result@1", key: "0", messageId: "msg_r", body: "Looks fine." },
		]);
		expect(toCardViewModels(cards)).toEqual([]);
	});

	it("draws design@1 as its entries, and leaves out one whose data is not a list of artifacts", () => {
		const data = {
			artifacts: [
				{ id: "art_a", name: "A · Roomy", rationale: "Big rows" },
				{ id: "art_b", name: "B · Compact" },
			],
		};
		expect(toCardViewModels([{ type: "design", version: 1, data }])).toEqual([
			{
				kind: "design@1",
				key: "0",
				entries: [
					{ id: "art_a", name: "A · Roomy", rationale: "Big rows" },
					{ id: "art_b", name: "B · Compact", rationale: null },
				],
			},
		]);
		for (const bad of [{}, { artifacts: [] }, { artifacts: [{ id: 1, name: "x" }] }]) {
			expect(toCardViewModels([{ type: "design", version: 1, data: bad }])).toEqual([]);
		}
	});
});

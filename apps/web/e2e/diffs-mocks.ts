// The hub's side of diffs (#443, ADR-0036, ADR-0039): `GET /v1/artifacts/{id}` answers with the metadata of a diff artifact
// and its version chain (`get_artifact`), `GET /v1/artifacts/{id}/content` with its JSON and the headers the hub gives
// (`get_artifact_content`, `application/vnd.ai-hub.diff+json`). The documents are the workshop's fixtures: the hub's own
// JSON (`DiffContentV1`), as `hub diff post` sends it.

import {
	type FixtureDiff,
	fixtureDiffs,
} from "../src/features/diffs-specimens/types/diff-fixtures";
import type { components } from "../src/shared/api/schema.gen";
import type { Page } from "./fixtures";
import { annasAgent } from "./hub-mocks";

type Artifact = components["schemas"]["Artifact"];
type DiffCardV1 = components["schemas"]["DiffCardV1"];

const mediaType = "application/vnd.ai-hub.diff+json";

/** Who posts a diff fetched from the GitHub connection (#445): the hub itself. */
const hubActor = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" } as const;

function problem(status: number, code: string, title: string) {
	return {
		status,
		contentType: "application/problem+json",
		json: { type: "about:blank", title, status, code },
	};
}

function artifact(diff: FixtureDiff, withoutCommit: readonly string[] = []): Artifact {
	const index = diff.versions.indexOf(diff.id);
	// The commit a diff's head is (#849): none for a worktree diff, which the hub can't compare.
	const revision = diff.content.head.sha;
	return {
		id: diff.id,
		kind: "diff",
		thread_id: "msg_root",
		author: diff.author === "hub" ? hubActor : annasAgent,
		name: diff.content.title ?? "A diff",
		media_type: mediaType,
		size: JSON.stringify(diff.content).length,
		sha256: `sha-${diff.id}`,
		...(index > 0 && !diff.compare ? { supersedes: diff.versions[index - 1] } : {}),
		...(revision && !withoutCommit.includes(diff.id) ? { revision } : {}),
		...(diff.compare ? { compare: diff.compare } : {}),
		withdrawn: false,
		created_at: `2026-12-18T10:4${index + 1}:00Z`,
	};
}

/** What a test can do to the hub's diffs while the app is open. */
interface DiffsMock {
	/** The ids `get_artifact_content` was asked for, in order. */
	readonly contentAsked: string[];
	/** The hub now has a third version of the small diff (`artifact.posted` is the test's to publish). */
	addSmallVersion(): void;
	/** A push to the pull request: the hub now has its second version (`artifact.posted` is the test's to publish). */
	pushPullRequest(): void;
	/** A second push: the hub now has its third version. */
	pushPullRequestAgain(): void;
}

interface MockDiffsOptions {
	/** Versions the hub kept no commit for (a worktree diff, #849): a comparison can't use them. */
	readonly withoutCommit?: readonly string[];
}

/** Answers the two artifact reads for the fixture diffs, a withdrawn diff (`art_withdrawn`) and a design (`art_design`). */
export async function mockDiffs(page: Page, options: MockDiffsOptions = {}): Promise<DiffsMock> {
	const diffs = new Map(fixtureDiffs.map((diff) => [diff.id, diff]));
	// The pull request fetched from GitHub starts with its first version only; `pushPullRequest` adds the second (#445).
	const pullRequest = ["art_fixture_pr_1", "art_fixture_pr_2"];
	const pushedAgain = [...pullRequest, "art_fixture_pr_3"];
	const withoutCommit = options.withoutCommit ?? [];
	for (const id of pushedAgain) {
		const held = diffs.get(id) as FixtureDiff;
		diffs.set(id, { ...held, versions: pullRequest.slice(0, 1) });
	}
	const contentAsked: string[] = [];
	const idOf = (url: string) => decodeURIComponent(new URL(url).pathname.split("/")[3] ?? "");

	await page.route(
		(url) => /^\/v1\/artifacts\/[^/]+$/.test(url.pathname),
		(route) => {
			const id = idOf(route.request().url());
			const diff = diffs.get(id);
			if (id === "art_withdrawn" || id === "art_design") {
				const base = artifact(fixtureDiffs[0] as FixtureDiff);
				const gone =
					id === "art_withdrawn"
						? { withdrawn: true, withdrawn_at: "2026-12-18T11:00:00Z" }
						: { kind: "design" as const, media_type: "text/html" };
				return route.fulfill({ json: { artifact: { ...base, id, ...gone }, versions: [] } });
			}
			if (!diff) {
				return route.fulfill(problem(404, "artifact_not_found", "Artifact not found"));
			}
			return route.fulfill({
				json: {
					artifact: artifact(diff, withoutCommit),
					versions: diff.versions
						.flatMap((member) => diffs.get(member) ?? [])
						.map((member) => artifact(member, withoutCommit)),
				},
			});
		},
	);
	await page.route("**/v1/artifacts/*/content", (route) => {
		const id = idOf(route.request().url());
		contentAsked.push(id);
		if (id === "art_withdrawn") {
			return route.fulfill(problem(410, "artifact_withdrawn", "Withdrawn"));
		}
		if (id === "art_design") {
			return route.fulfill({
				status: 200,
				contentType: "text/html; charset=utf-8",
				body: "<p>a design</p>",
			});
		}
		const diff = diffs.get(id);
		if (!diff) {
			return route.fulfill(problem(404, "artifact_not_found", "Artifact not found"));
		}
		return route.fulfill({
			status: 200,
			headers: {
				"Content-Type": mediaType,
				"Content-Security-Policy": "default-src 'none'; sandbox",
				"X-Content-Type-Options": "nosniff",
				"Cache-Control": "private, no-cache",
				ETag: `"sha-${id}"`,
			},
			body: JSON.stringify(diff.content),
		});
	});
	return {
		contentAsked,
		pushPullRequest() {
			for (const id of pullRequest) {
				diffs.set(id, { ...(diffs.get(id) as FixtureDiff), versions: pullRequest });
			}
		},
		pushPullRequestAgain() {
			for (const id of pushedAgain) {
				diffs.set(id, { ...(diffs.get(id) as FixtureDiff), versions: pushedAgain });
			}
		},
		addSmallVersion() {
			const chain = ["art_fixture_small_1", "art_fixture_small_2", "art_fixture_small_3"];
			const small = diffs.get("art_fixture_small_2") as FixtureDiff;
			for (const id of chain) {
				const held = diffs.get(id) ?? { ...small, id };
				diffs.set(id, { ...held, versions: chain });
			}
		},
	};
}

/** A `diff@1` card as the hub writes it (`DiffCardV1`): the summary of a diff, never its hunks. */
export function diffCard(id: string): components["schemas"]["Card"] {
	const diff = fixtureDiffs.find((candidate) => candidate.id === id);
	if (!diff) {
		throw new Error(`no fixture diff ${id}`);
	}
	const { content } = diff;
	const data: DiffCardV1 = {
		artifact_id: id,
		...(content.title ? { title: content.title } : {}),
		source: {
			kind: content.source.kind,
			...(content.source.repo ? { repo: content.source.repo } : {}),
		},
		base: { ref: content.base.ref ?? "", sha: (content.base.sha ?? "").slice(0, 7) },
		head: { ref: content.head.ref ?? "", ...(content.head.dirty ? { dirty: true } : {}) },
		stats: content.stats,
		files: content.files.slice(0, 3).map((file) => ({
			path: file.path,
			status: file.status,
			additions: file.additions,
			deletions: file.deletions,
			...(file.collapsed ? { collapsed: file.collapsed.reason } : {}),
		})),
	};
	return { type: "diff", version: 1, data, text: `Diff: ${content.title ?? ""} (${id})` };
}

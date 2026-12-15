import { translate } from "@/core/i18n/translate";
import type { ResultCardData, ResultElementData } from "../types/command-result.types";

type Finding = Extract<ResultElementData, { kind: "finding" }>;

/** Lines in a fenced block, its fence longer than any run of backticks inside them (as the hub's text version does). */
export function fence(language: string, body: string): string {
	let ticks = "```";
	while (body.includes(ticks)) {
		ticks += "`";
	}
	return `${ticks}${language}\n${body.replace(/\n+$/, "")}\n${ticks}`;
}

const location = (path: string, line: number) => `${path}:${line}`;

/** A finding as Markdown: its severity, where, what, why, and its lines. Also what a reply to it quotes. */
export function findingMarkdown(f: Finding): string {
	const head = `**${translate(`commandResult.severity.${f.severity}`)} · \`${location(f.path, f.line)}\`** ${f.title}`;
	const parts = [head, f.note];
	if (f.excerpt) {
		parts.push(fence(f.excerpt.language ?? "", f.excerpt.code));
	}
	return parts.join("\n\n");
}

/** One hunk of a file as Markdown: the path, then the hunk as a diff block. What a reply to it quotes. */
export function hunkMarkdown(path: string, hunk: string): string {
	return `\`${path}\`\n\n${fence("diff", hunk)}`;
}

/** Each element as Markdown, as the hub's text version has it (ADR-0026 amendment 1), in Markdown's own forms. */
function elementMarkdown(e: ResultElementData): string {
	switch (e.kind) {
		case "text":
			return e.body.replace(/\n+$/, "");
		case "list":
			return e.rows
				.map((r) => {
					const extra = [r.reference, r.state].filter(Boolean).join(", ");
					return extra ? `- ${r.text} (${extra})` : `- ${r.text}`;
				})
				.join("\n");
		case "diagram":
			return `_${e.caption}_\n\n${fence(e.language ?? "mermaid", e.source)}`;
		case "code":
			return `\`${location(e.path, e.start_line ?? 1)}\`\n\n${fence(e.language ?? "", e.code)}`;
		case "diff":
			return e.hunks.map((h) => hunkMarkdown(e.path, h)).join("\n\n");
		case "finding":
			return findingMarkdown(e);
		case "facts":
			return [
				...(e.title ? [`**${e.title}**`] : []),
				...e.rows.map(
					(r) =>
						`- ${r.label}: ${r.link && r.link !== r.value ? `[${r.value}](${r.link})` : r.value}`,
				),
			].join("\n");
	}
}

/**
 * The card's text version, for Copy as Markdown: which command ran and where it stands, who asked and which agent answered
 * and about what, the headline, then every section under its title.
 */
export function toResultMarkdown(data: ResultCardData, superseded: boolean): string {
	const f = data.frame;
	const state = superseded ? "superseded" : f.state;
	const head = [
		`**/${f.command_id}**`,
		f.command_title,
		translate(
			`commandResult.state.${state === "running" || state === "failed" || state === "superseded" ? state : "done"}`,
		),
		...(data.outcome ? [data.outcome] : []),
	].join(" · ");
	const who = [
		translate("commandResult.meta.answered", {
			person: f.invoker.display_name,
			agent: f.agent.display_name,
		}),
		...(f.references ?? []).map((r) => r.label),
	].join(" · ");
	const parts = [head, who, data.headline];
	if (f.reason) {
		parts.push(translate("commandResult.markdown.failed", { reason: f.reason }));
	}
	for (const s of data.sections) {
		parts.push(`## ${s.title}`);
		parts.push(
			s.elements.length === 0
				? `_${translate("commandResult.empty.nothing")}_`
				: s.elements.map(elementMarkdown).join("\n\n"),
		);
	}
	return `${parts.join("\n\n")}\n`;
}

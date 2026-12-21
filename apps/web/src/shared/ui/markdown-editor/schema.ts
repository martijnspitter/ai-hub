// The one node of the presets we change: a code block keeps its whole info string (`js title="x"`), not just the
// language, so a fence is written back the way it was typed (decision 3, rule 4). `mermaid` and `vega-lite` fences are
// code blocks like any other, so a diagram's source is never reformatted.
import { codeBlockSchema } from "@milkdown/kit/preset/commonmark";

export const codeBlockWithInfo = codeBlockSchema.extendSchema((previous) => (ctx) => {
	const schema = previous(ctx);
	return {
		...schema,
		attrs: {
			language: { default: "", validate: "string" },
			meta: { default: "", validate: "string" },
		},
		parseDOM: [
			{
				tag: "pre",
				preserveWhitespace: "full",
				getAttrs: (dom) => {
					const data = (dom as HTMLElement).dataset;
					return { language: data.language ?? "", meta: data.meta ?? "" };
				},
			},
		],
		toDOM: (node) => {
			const language = String(node.attrs.language ?? "");
			const meta = String(node.attrs.meta ?? "");
			return [
				"pre",
				{
					...(language ? { "data-language": language } : {}),
					...(meta ? { "data-meta": meta } : {}),
				},
				["code", 0],
			];
		},
		parseMarkdown: {
			match: ({ type }) => type === "code",
			runner: (state, node, type) => {
				const value = node.value as string | null;
				state.openNode(type, {
					language: (node.lang as string | null) ?? "",
					meta: (node.meta as string | null) ?? "",
				});
				if (value) state.addText(value);
				state.closeNode();
			},
		},
		toMarkdown: {
			match: (node) => node.type.name === "code_block",
			runner: (state, node) => {
				state.addNode("code", undefined, node.content.firstChild?.text || "", {
					lang: node.attrs.language || null,
					meta: node.attrs.meta || null,
				});
			},
		},
	};
});

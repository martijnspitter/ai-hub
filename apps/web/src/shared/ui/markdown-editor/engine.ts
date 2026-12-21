// The Markdown engine of the editor: Milkdown's commonmark and GFM presets, cut down to what the renderer shows and
// pointed at the shared pipeline (ADR-0040 decisions 1 to 3). Nothing here draws: `createEngine()` is the editor without a
// view, which is what the corpus tests run, and the rich editor adds a view and the keys on the same list of plugins.
import { type Editor, remarkStringifyOptionsCtx } from "@milkdown/kit/core";
import type { MilkdownPlugin } from "@milkdown/kit/ctx";
import {
	blockquoteKeymap,
	bulletListKeymap,
	commonmark,
	createCodeBlockInputRule,
	headingKeymap,
	htmlAttr,
	htmlSchema,
	imageAttr,
	imageSchema,
	insertImageCommand,
	orderedListKeymap,
	paragraphKeymap,
	remarkHtmlTransformer,
	remarkPreserveEmptyLinePlugin,
	remarkUnsupportedPlugin,
	updateImageCommand,
} from "@milkdown/kit/preset/commonmark";
import { gfm, remarkGFMPlugin } from "@milkdown/kit/preset/gfm";
import { $remark } from "@milkdown/kit/utils";
import { markdownRemarkPlugins } from "@/shared/lib/markdown-pipeline";
import { codeBlockWithInfo } from "./schema";
import { type Handle, stringifyOptions, withTableDelimiters } from "./serializer";

/** What the editor leaves out of the presets, and why. */
const left = new Set<MilkdownPlugin>(
	[
		// Raw HTML is not in the renderer (ADR-0018), so it is not in the editor: `<T>` is text (the unsupported plugin below).
		htmlAttr,
		htmlSchema,
		remarkHtmlTransformer,
		// Images are not part of this ticket, and a pasted `![x](url)` must not fetch anything while it is being written:
		// it stays text.
		imageAttr,
		imageSchema,
		insertImageCommand,
		updateImageCommand,
		// An empty paragraph would be written as `<br />`.
		remarkPreserveEmptyLinePlugin,
		// Replaced by the rule of `schema.ts` (any info string) and by the pipeline's own remark plugin.
		createCodeBlockInputRule,
		remarkGFMPlugin,
		// The presets' digit chords (`⌘⌥0` to `⌘⌥8`, `⌘⇧B`) are other keys on other layouts (decision 6): the lists and the
		// quote have `⌘⌥L`, `⌘⌥O` and `⌘⌥Q` (`rich.ts`), and the headings are typed (`# `).
		bulletListKeymap,
		orderedListKeymap,
		blockquoteKeymap,
		headingKeymap,
		paragraphKeymap,
	].flatMap((plugin) => (Array.isArray(plugin) ? plugin : [plugin]) as MilkdownPlugin[]),
);

interface Extension {
	handlers?: Record<string, Handle | undefined>;
	extensions?: Extension[];
}

/** The handler an earlier plugin registered for a node type (the GFM table handler), found the way the engine finds it. */
const previousHandler = (extensions: Extension[], type: string): Handle | undefined =>
	extensions.reduce<Handle | undefined>(
		(found, extension) =>
			extension.handlers?.[type] ?? previousHandler(extension.extensions ?? [], type) ?? found,
		undefined,
	);

/** The one remark plugin of the editor: the shared pipeline (decision 2), then the table delimiters (rule 6). */
const pipeline = $remark(
	"hubMarkdownPipeline",
	() =>
		function () {
			this.use(markdownRemarkPlugins);
			// An attacher added while the processor freezes runs after this one, so the table handler is looked up in its own.
			this.use(function () {
				const data = this.data() as { toMarkdownExtensions?: Extension[] };
				data.toMarkdownExtensions ??= [];
				const extensions = data.toMarkdownExtensions;
				const table = previousHandler(extensions, "table");
				if (table) extensions.push({ handlers: { table: withTableDelimiters(table) } });
			});
		},
);

/** The plugins both the headless engine and the rich editor are made of. */
export function engineParts(): MilkdownPlugin[] {
	return [
		...commonmark.filter((plugin) => !left.has(plugin)),
		...gfm.filter((plugin) => !left.has(plugin)),
		...codeBlockWithInfo,
		pipeline,
		// After every other remark plugin: markdown the schema has no node for (raw HTML, an image) becomes text.
		remarkUnsupportedPlugin,
	].flat();
}

/** Writes the options of rule 1 to 6 into the editor's `remark-stringify` configuration. */
export function configureStringify(editor: Editor): Editor {
	return editor.config((ctx) => {
		ctx.update(remarkStringifyOptionsCtx, (previous) => ({
			...previous,
			...stringifyOptions,
			handlers: { ...previous.handlers, ...stringifyOptions.handlers },
		}));
	});
}

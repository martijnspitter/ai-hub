// The one list of remark plugins that read a message body (ADR-0040 decision 2). The renderer (`shared/ui/markdown.tsx`)
// and the editor (`shared/ui/markdown-editor`) both take their plugins from here, so a text means the same in the
// field and in the thread. Nobody lists `remarkGfm` anywhere else.
//
// The renderer adds what turns mdast into React (remark-rehype is inside react-markdown, then sanitizing, mentions and
// references); the editor adds only what turns mdast into a ProseMirror document (Milkdown's transformer). Neither
// adds a parser extension of its own: Milkdown's commonmark preset ships `micromark-extension-cjk-friendly` as a
// separate plugin (`remarkCjkFriendlyPlugin`) and the editor does not use it, so emphasis next to CJK text reads as it
// does in the renderer. Adding an extension for both is a change to this list, and the parity test says if one side
// was missed.
import type { Root } from "mdast";
import remarkGfm from "remark-gfm";
import remarkParse from "remark-parse";
import { type PluggableList, unified } from "unified";

/** The remark plugins after `remark-parse`, in the order they run. */
export const markdownRemarkPlugins: PluggableList = [[remarkGfm, { tablePipeAlign: false }]];

/** Reads Markdown into mdast with the shared pipeline: what the renderer and the editor agree on. */
export function parseMarkdown(markdown: string): Root {
	const processor = unified().use(remarkParse).use(markdownRemarkPlugins);
	return processor.runSync(processor.parse(markdown)) as Root;
}

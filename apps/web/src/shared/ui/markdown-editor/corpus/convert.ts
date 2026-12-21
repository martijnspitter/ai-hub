// The editor without a view (Milkdown's `enableView(false)`): Markdown in, a ProseMirror document, Markdown out. What
// the corpus tests run; no DOM needed.
import { defaultValueCtx, Editor, parserCtx, schemaCtx, serializerCtx } from "@milkdown/kit/core";
import { configureStringify, engineParts } from "../engine";

export interface Converter {
	/** `serialize(load(markdown))`, without the final newline the serializer adds. */
	readonly roundTrip: (markdown: string) => string;
	/** What the editor writes for a document of one paragraph that holds exactly `text` (typed, not parsed). */
	readonly writeText: (text: string) => string;
	readonly destroy: () => Promise<void>;
}

const noFinalNewline = (markdown: string) => markdown.replace(/\n$/, "");

export async function createConverter(): Promise<Converter> {
	const editor = await configureStringify(
		Editor.make()
			.enableView(false)
			.config((ctx) => ctx.set(defaultValueCtx, "")),
	)
		.use(engineParts())
		.create();
	return {
		roundTrip: (markdown) =>
			noFinalNewline(editor.action((ctx) => ctx.get(serializerCtx)(ctx.get(parserCtx)(markdown)))),
		writeText: (text) =>
			noFinalNewline(
				editor.action((ctx) => {
					const { nodes } = ctx.get(schemaCtx);
					const paragraph = nodes.paragraph?.create(null, ctx.get(schemaCtx).text(text));
					const doc = nodes.doc?.create(null, paragraph);
					if (!doc) throw new Error("the schema has no doc");
					return ctx.get(serializerCtx)(doc);
				}),
			),
		destroy: () => editor.destroy().then(() => undefined),
	};
}

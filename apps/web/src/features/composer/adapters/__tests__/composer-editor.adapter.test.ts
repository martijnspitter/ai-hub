import { describe, expect, it, vi } from "vitest";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import { createComposerEditorAdapter } from "../composer-editor.adapter";

function editor() {
	return {
		focus: vi.fn(),
		format: vi.fn(),
		replaceBeforeCaret: vi.fn(),
	} satisfies MarkdownEditorHandle;
}

describe("composer editor adapter", () => {
	it("acts on the editor of the composer it is told about, and on no other", () => {
		const adapter = createComposerEditorAdapter();
		const one = editor();
		const two = editor();
		adapter.attach("c1", one);
		adapter.attach("c2", two);

		adapter.format("c1", "bold");
		adapter.replaceBeforeCaret("c2", 3, "@anna ");

		expect(one.format).toHaveBeenCalledWith("bold");
		expect(two.format).not.toHaveBeenCalled();
		expect(two.replaceBeforeCaret).toHaveBeenCalledWith(3, "@anna ");
		expect(one.replaceBeforeCaret).not.toHaveBeenCalled();
	});

	it("does nothing once the editor is gone, or before it was there", () => {
		const adapter = createComposerEditorAdapter();
		const one = editor();
		adapter.attach("c1", one);
		adapter.attach("c1", null);

		adapter.format("c1", "bold");
		adapter.format("missing", "bold");

		expect(one.format).not.toHaveBeenCalled();
	});

	it("focuses after the frame, once what changed has rendered", () => {
		const frames: FrameRequestCallback[] = [];
		vi.stubGlobal("requestAnimationFrame", (callback: FrameRequestCallback) =>
			frames.push(callback),
		);
		const adapter = createComposerEditorAdapter();
		const one = editor();
		adapter.attach("c1", one);

		adapter.focus("c1");
		expect(one.focus).not.toHaveBeenCalled();
		for (const frame of frames) frame(0);

		expect(one.focus).toHaveBeenCalledOnce();
		vi.unstubAllGlobals();
	});
});

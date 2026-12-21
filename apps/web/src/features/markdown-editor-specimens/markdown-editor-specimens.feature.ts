import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of the Markdown editor (ADR-0040): the shared `MarkdownEditor` in its states and on a phone,
 * live, with what it reports written out under it. Nothing runs here but the editor itself.
 */
export const markdownEditorSpecimensFeature = defineFeature({ name: "markdown-editor-specimens" });

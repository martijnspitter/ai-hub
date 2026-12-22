import { useCallback } from "react";
import { useInjected } from "@/core/di/use-injected";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import { ComposerServiceToken } from "../services/composer.service";

/**
 * The composer's Markdown editor, for the commands that act on the field itself (a format key, a picked suggestion): the
 * view hands over the editor's handle as it mounts and takes it back as it unmounts. One function for the life of the
 * composer, so the editor does not hand its handle over again on every render.
 */
export function useComposerEditor(scope: string) {
	const service = useInjected(ComposerServiceToken);
	const attach = useCallback(
		(editor: MarkdownEditorHandle | null) => void service.changeEditor(scope, editor),
		[service, scope],
	);
	return { handlers: { onEditor: attach } };
}

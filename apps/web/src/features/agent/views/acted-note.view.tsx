import type { ActedNote } from "../types/agent.types";

/** The quiet note of #608: a session acted before saying what it would do; the tool is its hover text. Nothing without one. */
export function ActedNoteView({ note }: { note: ActedNote | null | undefined }) {
	if (!note) {
		return null;
	}
	return (
		<span
			className="text-ink-muted text-xs"
			data-testid="acted-note"
			title={note.title ?? undefined}
		>
			{note.text}
		</span>
	);
}

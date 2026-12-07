import { translate } from "@/core/i18n/translate";
import { useThreadLink } from "../use-cases/use-thread-link.use-case";

/** `/threads/<id>`: a moment of "Opening the thread…" before it is replaced by the thread's page. */
export function ThreadLinkView({ threadId }: { threadId: string }) {
	useThreadLink(threadId);
	return (
		<p role="status" className="p-6 text-ink-muted text-sm">
			{translate("threadLink.opening")}
		</p>
	);
}

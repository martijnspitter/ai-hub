import { translate } from "@/core/i18n/translate";
import type { DiffSearch } from "@/shared/lib/panel";
import { useDiff } from "../use-cases/use-diff.use-case";
import { DiffBodyView } from "./diff-body.view";

/**
 * A diff full width (`/threads/$threadId/diff/$diffId`, #443): its own place, not beside the thread. On a phone it is the
 * whole screen, unified only, with the code scrolling sideways inside its block.
 */
export function DiffPageView({
	threadId,
	diffId,
	search,
}: {
	threadId: string;
	diffId: string;
	search: DiffSearch;
}) {
	const { viewModel, handlers } = useDiff({
		surface: "page",
		threadId,
		threadPath: "",
		diffId,
		search,
	});
	return (
		<section
			aria-label={translate("diffs.page.label")}
			data-diff-page
			className="flex h-full min-h-0 flex-col max-md:fixed max-md:inset-0 max-md:z-30 max-md:h-auto max-md:bg-surface"
		>
			<DiffBodyView viewModel={viewModel} handlers={handlers} surface="page" />
		</section>
	);
}

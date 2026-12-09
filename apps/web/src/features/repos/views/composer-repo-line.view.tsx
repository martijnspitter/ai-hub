import { Button } from "@/shared/ui/button";
import { useComposerRepo } from "../use-cases/use-composer-repo.use-case";

/** One line above the editor while this thread starts in another repo (#604): "This thread will work in acme/api · Change". */
export function ComposerRepoLineView({
	scope,
	chosen,
	current,
}: {
	scope: string;
	chosen: string;
	current: string;
}) {
	const { viewModel, handlers } = useComposerRepo(scope, chosen, current);
	if (!viewModel.line) {
		return null;
	}
	return (
		<p
			data-testid="composer-repo-line"
			className="flex basis-full items-center gap-2 text-ink-muted text-xs"
		>
			<span className="min-w-0 truncate">{viewModel.line.text}</span>
			<Button type="button" variant="ghost" className="shrink-0" onClick={handlers.onChoose}>
				{viewModel.line.changeLabel}
			</Button>
		</p>
	);
}

import { ComposerRepoLineView } from "./composer-repo-line.view";
import { ComposerRepoMenuView } from "./composer-repo-menu.view";

/** What the composer shows while a new thread can start in another repo (#604): the line above it and the menu to change it. */
export function ComposerRepoView(props: { scope: string; chosen: string; current: string }) {
	return (
		<>
			<ComposerRepoLineView {...props} />
			<ComposerRepoMenuView {...props} />
		</>
	);
}

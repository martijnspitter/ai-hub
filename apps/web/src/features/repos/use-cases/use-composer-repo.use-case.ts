import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { toThreadRepoLine } from "../services/repo-tag.mapper";

/** The chord of `composer.chooseRepo` (see `chat/actions/composer.action.ts`). */
const chooseRepoBinding = "mod+shift+g";

/**
 * The repo of the thread a composer starts (#604): the line above the editor and the composer menu's "Start in another
 * repo…", both `composer.chooseRepo`. `scope` is the composer's draft, `chosen` the repo picked for this thread ("" for
 * none), `current` the repo the thread would work in (the picker marks it).
 */
export function useComposerRepo(scope: string, chosen: string, current: string) {
	const actions = useInjected(ActionServiceToken);
	return {
		viewModel: {
			line: toThreadRepoLine(chosen),
			keys: formatBinding(chooseRepoBinding, isMacPlatform()),
		},
		handlers: {
			onChoose: () =>
				void actions.runById(
					"composer.chooseRepo",
					contextOf({ composerScope: scope, composerRepo: current }),
				),
		},
	};
}

import { useSelector } from "react-redux";
import { selectComposerMe } from "../store/composer-me.slice";
import type { ComposerMe } from "../types/composer.types";

/** Who the composer writes as, and your agent's handle. Null before bootstrap. */
export function useComposerMeRepository(): ComposerMe | null {
	return useSelector(selectComposerMe);
}

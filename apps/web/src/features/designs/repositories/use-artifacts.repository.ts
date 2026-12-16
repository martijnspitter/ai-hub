import { useSelector } from "react-redux";
import { type DesignsRootState, selectArtifacts } from "../store/designs.slice";
import type { Artifact } from "../types/design.types";

/** The artifacts read so far, by id. */
export function useArtifactsRepository(): Readonly<Record<string, Artifact>> {
	return useSelector((state: DesignsRootState) => selectArtifacts(state));
}

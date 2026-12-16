import { useSelector } from "react-redux";
import {
	type DesignsRootState,
	selectArtifactFailures,
	selectArtifacts,
} from "../store/designs.slice";
import type { Artifact } from "../types/design.types";

/** The artifacts read so far, by id. */
export function useArtifactsRepository(): Readonly<Record<string, Artifact>> {
	return useSelector((state: DesignsRootState) => selectArtifacts(state));
}

/** The problem code of the last refused read of each artifact, by id. */
export function useArtifactFailuresRepository(): Readonly<Record<string, string>> {
	return useSelector((state: DesignsRootState) => selectArtifactFailures(state));
}

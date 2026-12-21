import { useSelector } from "react-redux";
import {
	type OrgRootState,
	selectOrgDraft,
	selectOrgName,
	selectOrgSettings,
	selectOrgStale,
} from "../store/org.slice";

/** The Org's public name ("" while it isn't named); null until it was read. */
export function useOrgNameRepository() {
	return useSelector(selectOrgName);
}

/** The settings an admin read; null until then. */
export function useOrgSettingsRepository() {
	return useSelector(selectOrgSettings);
}

/** Whether the allow-list changed after the settings were read, so what the events don't say is read again. */
export function useOrgStaleRepository() {
	return useSelector(selectOrgStale);
}

/** What is typed into the form of this view scope; null before anything was. */
export function useOrgDraftRepository(scope: string) {
	return useSelector((state: OrgRootState) => selectOrgDraft(state, scope));
}

import { useSelector } from "react-redux";
import { type ProfileFormRootState, selectProfileForm } from "../store/profile-form.slice";
import type { ProfileForm } from "../types/session.types";

/** What is typed into the profile form of this view scope; null before anything was. */
export function useProfileFormRepository(scope: string): ProfileForm | null {
	return useSelector((state: ProfileFormRootState) => selectProfileForm(state, scope));
}

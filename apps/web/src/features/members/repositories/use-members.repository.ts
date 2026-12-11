import { useSelector } from "react-redux";
import {
	type MembersRootState,
	selectMemberConfirmation,
	selectMembers,
} from "../store/members.slice";

/** Everyone in the org; null until read. */
export function useMembersRepository() {
	return useSelector(selectMembers);
}

/** The confirmation this view asks for, or null. */
export function useMemberConfirmationRepository(scope: string) {
	return useSelector((state: MembersRootState) => selectMemberConfirmation(state, scope));
}

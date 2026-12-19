import { useSelector } from "react-redux";
import { type AddressedRootState, selectAddressed } from "../store/addressed.slice";

/** The agents a conversation's messages are for; undefined when it was never opened through an agent. */
export function useAddressedRepository(
	conversationId: string | null,
): readonly string[] | undefined {
	return useSelector((state: AddressedRootState) =>
		conversationId === null ? undefined : selectAddressed(state, conversationId),
	);
}

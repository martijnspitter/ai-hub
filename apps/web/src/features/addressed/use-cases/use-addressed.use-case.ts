import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useAddressedRepository } from "../repositories/use-addressed.repository";
import { toAddressedChips } from "../services/addressed.mapper";
import { AddressedServiceToken } from "../services/addressed.service";
import type { AddressedPerson, AddressedViewModel } from "../types/addressed.types";

export interface AddressedInput {
	/** The direct conversation the composer writes a new thread in; null where nothing is addressed (a reply, a channel). */
	readonly conversationId: string | null;
	readonly people: readonly AddressedPerson[];
	/** Your own agent's handle: a conversation with it has nobody else to address. */
	readonly ownAgent: string | null;
}

/**
 * Who the messages written in a conversation are for (#833). A conversation opened through `anna/agent` is the one of
 * Anna and you, so its composer says "For Anna's agent" and every message names her agent as `addressed`; removing the
 * chip makes them go to Anna only. `handles` are what the composer sends.
 */
export function useAddressed({ conversationId, people, ownAgent }: AddressedInput) {
	const service = useInjected(AddressedServiceToken);
	const kept = useAddressedRepository(conversationId);
	useEffect(() => {
		if (conversationId) {
			void service.restore(conversationId);
		}
	}, [service, conversationId]);
	// What the chip says is kept for the tab, once it is known (a restore may bring it).
	useEffect(() => {
		if (conversationId && kept) {
			void service.changeKept(conversationId, kept);
		}
	}, [service, conversationId, kept]);
	const handles = (kept ?? []).filter((handle) => handle !== ownAgent);
	const viewModel: AddressedViewModel = { chips: toAddressedChips(handles, people) };
	// Removes one agent from who the messages are for: the person took its chip away.
	const change = (handle: string) => {
		if (conversationId) {
			void service.change(
				conversationId,
				handles.filter((other) => other !== handle),
			);
		}
	};
	return { handles, viewModel, change };
}

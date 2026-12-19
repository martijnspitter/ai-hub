/** Someone the composer knows by handle: enough to say whose agent a message is for. */
export interface AddressedPerson {
	readonly handle: string;
	readonly displayName: string;
}

/** One "For Anna's agent" chip above the composer's input. */
export interface AddressedChip {
	readonly handle: string;
	readonly label: string;
	readonly removeLabel: string;
}

export interface AddressedViewModel {
	readonly chips: readonly AddressedChip[];
}

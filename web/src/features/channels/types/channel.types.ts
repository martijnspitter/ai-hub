export interface Channel {
	readonly id: string;
	readonly name: string;
	readonly topic: string;
}

/** Payload of the `channel.created` event (internal/modules/messaging/domain.ChannelCreated). */
export interface ChannelCreatedPayload {
	readonly space_id: string;
	readonly name: string;
	readonly topic?: string;
	readonly created_by: string;
}

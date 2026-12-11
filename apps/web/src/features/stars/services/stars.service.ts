import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { SetChannelStarCommand } from "../commands/set-channel-star.command";
import { SetDirectConversationStarCommand } from "../commands/set-direct-conversation-star.command";
import { TakeLocalStarsCommand } from "../commands/take-local-stars.command";
import { type KnownSpaces, starsToSend } from "./local-stars-move.mapper";

export interface IStarsService {
	/** Sends the stars this browser kept before they lived on the hub, once, and drops them from its preferences (#663). */
	loadLocalStars(known: KnownSpaces): Promise<void>;
}

export const StarsServiceToken = createToken<IStarsService>("StarsService");

export class StarsService implements IStarsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async loadLocalStars(known: KnownSpaces): Promise<void> {
		const taken = await this.#bus.execute(TakeLocalStarsCommand());
		if (!taken.ok) return;
		for (const { kind, spaceId } of starsToSend(taken.value, known)) {
			const star = { spaceId, starred: true };
			await this.#bus.execute(
				kind === "channel" ? SetChannelStarCommand(star) : SetDirectConversationStarCommand(star),
			);
		}
	}
}

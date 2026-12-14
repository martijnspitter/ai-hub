import { defineReadCommand } from "@/core/commands/read-command";
import type { IAsksAdapter } from "../adapters/asks.adapter";
import { askRead } from "../store/ask-reads.slice";

/** operationId `get_ask`: reads one ask by id for the context an ask card shows (#621) and its answer's note (#734); it keeps nothing live. */
export const GetAskCommand = defineReadCommand({
	type: "get_ask",
	read: (a: IAsksAdapter, payload: { readonly askId: string }) => a.getAsk(payload.askId),
	store: (read, payload) => askRead({ askId: payload.askId, ...read }),
});

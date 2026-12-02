import type { components } from "./schema.gen.ts";

// The API shapes the bridge uses, generated from packages/api/openapi.yaml (`make gen`).
type Schemas = components["schemas"];

export type Actor = Schemas["Actor"];
export type Channel = Schemas["Channel"];
export type DirectConversation = Schemas["DirectConversation"];
export type InboxItem = Schemas["InboxItem"];
export type Me = Schemas["Me"];
export type Message = Schemas["Message"];
export type Problem = Schemas["Problem"];
export type Thread = Schemas["Thread"];
export type ThreadSession = Schemas["ThreadSession"];

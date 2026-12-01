import type { components } from "@/shared/api/schema.gen";

/** What `get_server_info` returns: the hub's version and whether it runs in dev mode. */
export type ServerInfo = components["schemas"]["ServerInfo"];

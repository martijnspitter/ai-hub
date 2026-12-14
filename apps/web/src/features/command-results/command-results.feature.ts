import { defineFeature } from "@/core/di/feature";

/**
 * The command result card (#752, ADR-0038 amendment 2). For now only its workshop specimens, for the owner to pick a
 * layout per command; the card itself, its events and its actions come with the slices that build it.
 */
export const commandResultsFeature = defineFeature({ name: "command-results" });

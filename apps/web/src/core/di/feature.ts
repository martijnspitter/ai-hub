// A feature describes itself once (`features/<name>/<name>.feature.ts`, exported through its `index.ts`) and
// `app/features.ts` lists it. The composition root (`app/bootstrap.ts`) and the store (`app/store.ts`) iterate that
// list, so adding a feature never edits them: its reducers, event types, actions, command views and message settlers
// are collected from here, and `register` wires its adapters, services and command handlers.
import type { ReducersMapObject } from "@reduxjs/toolkit";
import type { ActionDefinition } from "../actions/action";
import type { ActionRegistry } from "../actions/action-registry";
import type { CommandViewDefinition } from "../actions/command-view";
import type { CommandBus } from "../commands/command-bus";
import type { ThenOpenRegistry } from "../commands/then-open";
import type { Settler } from "../middleware/settle.middleware";
import type { EventType } from "../types/hub-event.types";
import type { Container } from "./container";

/** What a feature's `register` may use: the app's, never another feature's. */
export interface FeatureContext {
	readonly container: Container;
	readonly bus: CommandBus;
	/** Every registered action (the command centre lists them). */
	readonly registry: ActionRegistry;
	/** Where "run this command, then open the result" leads (`core/commands/then-open.ts`). */
	readonly thenOpen: ThenOpenRegistry;
	readonly currentPath: () => string;
	/** Opens a path the way any link does, through the `nav.open` action. */
	readonly openPath: (path: string) => void;
}

export interface Feature<R extends ReducersMapObject = ReducersMapObject> {
	readonly name: string;
	/** Redux slices by state key. Reset on `signedOut` inside the slice. */
	readonly reducers?: R;
	/** Event types the feature projects: the SSE adapter subscribes to them. Typed from the spec, so a renamed event fails to compile. */
	readonly eventTypes?: readonly EventType[];
	readonly actions?: readonly ActionDefinition[];
	/** Drill-down views of the command centre (ADR-0033). */
	readonly commandViews?: readonly CommandViewDefinition[];
	/** Commands whose result becomes an action (a settled pending message), by command type. */
	readonly settlers?: Readonly<Record<string, Settler>>;
	/** Registers adapters, services and command handlers. Features register in the order of `app/features.ts`. */
	readonly register?: (context: FeatureContext) => void;
}

export function defineFeature<R extends ReducersMapObject = Record<never, never>>(
	feature: Feature<R>,
): Feature<R> {
	return feature;
}

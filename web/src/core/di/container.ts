// A small in-repo DI container (ADR-0003, ADR-0018). Services, adapters and the command bus are registered once at
// bootstrap and resolved lazily as singletons. Use cases and repositories reach them through `useInjected(token)`.

/** A typed key for one registration. The `T` parameter only exists for type inference. */
export interface Token<T> {
	readonly name: string;
	readonly _type?: T;
}

export function createToken<T>(name: string): Token<T> {
	return { name };
}

export type Factory<T> = (container: Container) => T;

export class Container {
	readonly #factories = new Map<Token<unknown>, Factory<unknown>>();
	readonly #instances = new Map<Token<unknown>, unknown>();
	readonly #resolving = new Set<Token<unknown>>();

	/** Registers a lazily created singleton. Registering the same token twice is a wiring bug. */
	register<T>(token: Token<T>, factory: Factory<T>): this {
		if (this.#factories.has(token)) {
			throw new Error(`di: ${token.name} is already registered`);
		}
		this.#factories.set(token, factory);
		return this;
	}

	registerValue<T>(token: Token<T>, value: T): this {
		return this.register(token, () => value);
	}

	resolve<T>(token: Token<T>): T {
		if (this.#instances.has(token)) {
			return this.#instances.get(token) as T;
		}
		const factory = this.#factories.get(token);
		if (!factory) {
			throw new Error(`di: ${token.name} is not registered`);
		}
		if (this.#resolving.has(token)) {
			throw new Error(`di: circular dependency while resolving ${token.name}`);
		}
		this.#resolving.add(token);
		try {
			const instance = factory(this) as T;
			this.#instances.set(token, instance);
			return instance;
		} finally {
			this.#resolving.delete(token);
		}
	}
}

import { describe, expect, it } from "vitest";
import { Container, createToken } from "../container";

describe("Container", () => {
	it("creates a registration once and returns the same instance", () => {
		const counter = createToken<{ id: number }>("counter");
		let created = 0;
		const container = new Container().register(counter, () => ({ id: ++created }));

		expect(container.resolve(counter)).toBe(container.resolve(counter));
		expect(created).toBe(1);
	});

	it("resolves dependencies through the container", () => {
		const base = createToken<string>("base");
		const greeting = createToken<string>("greeting");
		const container = new Container()
			.registerValue(base, "hub")
			.register(greeting, (c) => `hello ${c.resolve(base)}`);

		expect(container.resolve(greeting)).toBe("hello hub");
	});

	it("rejects unknown tokens, double registrations and cycles", () => {
		const a = createToken<unknown>("a");
		const b = createToken<unknown>("b");
		const container = new Container();

		expect(() => container.resolve(a)).toThrow("a is not registered");

		container.register(a, (c) => c.resolve(b)).register(b, (c) => c.resolve(a));
		expect(() => container.register(a, () => 1)).toThrow("a is already registered");
		expect(() => container.resolve(a)).toThrow("circular dependency");
	});
});

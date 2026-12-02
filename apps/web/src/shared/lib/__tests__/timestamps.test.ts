import { describe, expect, it } from "vitest";
import { compareTimestamps } from "../timestamps";

describe("compareTimestamps", () => {
	it("orders by time, including microseconds Date can't see", () => {
		expect(compareTimestamps("2026-12-01T10:00:00Z", "2026-12-01T10:00:01Z")).toBeLessThan(0);
		expect(compareTimestamps("2026-12-01T10:00:00.5Z", "2026-12-01T10:00:00Z")).toBeGreaterThan(0);
		expect(
			compareTimestamps("2026-12-01T10:00:00.000002Z", "2026-12-01T10:00:00.000001Z"),
		).toBeGreaterThan(0);
		expect(compareTimestamps("2026-12-01T10:00:00.1Z", "2026-12-01T10:00:00.100Z")).toBe(0);
	});

	it("respects time zone offsets", () => {
		expect(compareTimestamps("2026-12-01T11:00:00+01:00", "2026-12-01T10:00:00Z")).toBe(0);
		expect(compareTimestamps("2026-12-01T11:00:00+01:00", "2026-12-01T10:30:00Z")).toBeLessThan(0);
	});
});

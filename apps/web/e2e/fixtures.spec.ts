import { expect, test } from "./fixtures";

// Proves the guard works: the unmocked call below must fail the test (test.fail keeps the suite green).
test.fail("an unmocked /v1 call fails the test", async ({ page }) => {
	await page.goto("/");
	await page.evaluate(() => fetch("/v1/definitely-not-mocked", { method: "POST" }));
	expect(true).toBe(true);
});

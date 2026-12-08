import { describe, expect, it } from "vitest";
import { threadTitle } from "../thread-title.mapper";

describe("threadTitle", () => {
	it("takes the first line with text, without Markdown marks", () => {
		expect(threadTitle("\n## **Plan** for `#159`\nmore")).toBe("Plan for #159");
		expect(threadTitle("> quoted\n")).toBe("quoted");
		expect(threadTitle("- [x] item")).toBe("[x] item");
	});

	it("skips code unless the message is only code", () => {
		expect(threadTitle("```go\nfunc main() {}\n```\nThe fix")).toBe("The fix");
		expect(threadTitle("```go\n\nfunc main() {}\n```")).toBe("func main() {}");
		expect(threadTitle("   ")).toBe("(no text)");
	});
});

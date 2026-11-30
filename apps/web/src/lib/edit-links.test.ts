import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./api", () => ({
	api: vi.fn().mockResolvedValue({ shareSlug: "k3x9QaB2cD" }),
}));

const { api } = await import("./api");
const { editLinkUrl, openEditLink, withoutProtocol } = await import(
	"./edit-links"
);

afterEach(() => {
	vi.mocked(api).mockClear();
});

describe("editLinkUrl", () => {
	it("builds the edit link on the given origin", () => {
		expect(editLinkUrl("https://pouch.app", "3f9c1a7e")).toBe(
			"https://pouch.app/edit/3f9c1a7e",
		);
	});
});

describe("withoutProtocol", () => {
	it.each([
		["https://pouch.app/edit/Ab3x9QkZ", "pouch.app/edit/Ab3x9QkZ"],
		["http://localhost:3000/edit/Ab3x9QkZ", "localhost:3000/edit/Ab3x9QkZ"],
		["pouch.app/edit/Ab3x9QkZ", "pouch.app/edit/Ab3x9QkZ"],
	])("shows %s as %s", (url, shown) => {
		expect(withoutProtocol(url)).toBe(shown);
	});
});

describe("openEditLink", () => {
	it("posts the token in the body and returns the list it opened", async () => {
		await expect(openEditLink("Ab3x9QkZ")).resolves.toEqual({
			shareSlug: "k3x9QaB2cD",
		});

		expect(api).toHaveBeenCalledWith("/edit-links/open", {
			method: "POST",
			body: '{"token":"Ab3x9QkZ"}',
		});
	});
});

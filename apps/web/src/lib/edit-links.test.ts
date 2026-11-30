import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./api", () => ({
	api: vi.fn().mockResolvedValue({ shareSlug: "k3x9QaB2cD" }),
}));

const { api } = await import("./api");
const { listLinkUrl, openListLink, withoutProtocol } = await import(
	"./edit-links"
);

afterEach(() => {
	vi.mocked(api).mockClear();
});

describe("listLinkUrl", () => {
	it.each([
		["edit", "https://pouch.app/edit/Ab3x9QkZ"],
		["collaborator", "https://pouch.app/join/Ab3x9QkZ"],
	] as const)("builds the %s link", (kind, url) => {
		expect(listLinkUrl(kind, "https://pouch.app", "Ab3x9QkZ")).toBe(url);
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

describe("openListLink", () => {
	it.each([
		["edit", "/edit-links/open"],
		["collaborator", "/collaborator-links/open"],
	] as const)("posts a %s token to %s", async (kind, path) => {
		await expect(openListLink(kind, "Ab3x9QkZ")).resolves.toEqual({
			shareSlug: "k3x9QaB2cD",
		});

		expect(api).toHaveBeenCalledWith(path, {
			method: "POST",
			body: '{"token":"Ab3x9QkZ"}',
		});
	});
});

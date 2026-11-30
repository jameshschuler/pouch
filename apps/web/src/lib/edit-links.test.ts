import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("./api", () => ({
	api: vi.fn().mockResolvedValue({ listId: "list-1" }),
}));

const { api } = await import("./api");
const {
	editLinkUrl,
	isEditLinkSaved,
	markEditLinkSaved,
	openEditLink,
	withoutProtocol,
} = await import("./edit-links");

function memoryStorage(): Storage {
	const items = new Map<string, string>();
	return {
		get length() {
			return items.size;
		},
		clear: () => items.clear(),
		getItem: (key) => items.get(key) ?? null,
		key: (index) => [...items.keys()][index] ?? null,
		removeItem: (key) => items.delete(key),
		setItem: (key, value) => items.set(key, value),
	};
}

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

describe("isEditLinkSaved", () => {
	it("is false until the list is marked saved", () => {
		const storage = memoryStorage();

		expect(isEditLinkSaved(storage, "list-1")).toBe(false);
		markEditLinkSaved(storage, "list-1");
		expect(isEditLinkSaved(storage, "list-1")).toBe(true);
	});

	it("keeps each list separate", () => {
		const storage = memoryStorage();

		markEditLinkSaved(storage, "list-1");

		expect(isEditLinkSaved(storage, "list-2")).toBe(false);
	});
});

describe("openEditLink", () => {
	it("posts the token in the body and returns the list it opened", async () => {
		await expect(openEditLink("Ab3x9QkZ")).resolves.toEqual({
			listId: "list-1",
		});

		expect(api).toHaveBeenCalledWith("/edit-links/open", {
			method: "POST",
			body: '{"token":"Ab3x9QkZ"}',
		});
	});
});

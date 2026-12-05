export function formatPrice(cents: number, currency: string): string {
	return new Intl.NumberFormat("en-US", { style: "currency", currency }).format(
		cents / 100,
	);
}

export const defaultCurrency = "USD";

export function parsePrice(text: string): number | null | undefined {
	const amount = text.trim().replace(/^\$/, "").replaceAll(",", "");
	if (amount === "") {
		return null;
	}
	if (!/^\d+(\.\d{1,2})?$/.test(amount)) {
		return undefined;
	}
	return Math.round(Number(amount) * 100);
}

export function priceInput(cents: number | null): string {
	return cents === null ? "" : (cents / 100).toFixed(2);
}

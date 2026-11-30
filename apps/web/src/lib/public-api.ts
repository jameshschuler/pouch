import { readResponse } from "./http-errors";

export async function publicApi<T>(
	path: string,
	init: RequestInit = {},
): Promise<T> {
	const response = await fetch(
		`${import.meta.env.VITE_API_URL}/api/v1${path}`,
		init,
	);
	return readResponse<T>(response);
}

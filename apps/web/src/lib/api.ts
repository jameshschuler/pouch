import { ApiError } from "./http-errors";
import { ensureSession } from "./supabase";

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
	const session = await ensureSession();
	const headers = new Headers(init.headers);
	if (!headers.has("Content-Type")) {
		headers.set("Content-Type", "application/json");
	}
	headers.set("Authorization", `Bearer ${session.access_token}`);
	const response = await fetch(
		`${import.meta.env.VITE_API_URL}/api/v1${path}`,
		{ ...init, headers },
	);

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw new ApiError(response.status, body.error ?? response.statusText);
	}
	if (response.status === 204) {
		return undefined as T;
	}
	return response.json() as Promise<T>;
}

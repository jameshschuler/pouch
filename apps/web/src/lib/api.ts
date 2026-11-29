import { ensureSession } from "./supabase";

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string,
	) {
		super(message);
	}
}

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

const maxRetries = 3;

export function shouldRetry(failureCount: number, error: unknown): boolean {
	if (error instanceof ApiError && error.status < 500) {
		return false;
	}
	return failureCount < maxRetries;
}

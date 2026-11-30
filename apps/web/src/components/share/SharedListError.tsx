import { useRouter } from "@tanstack/react-router";
import { ErrorState } from "#/components/shared/ErrorState";

export function SharedListError() {
	const router = useRouter();
	return (
		<ErrorState
			message="Couldn't load this list. Try again."
			onRetry={() => router.invalidate()}
		/>
	);
}

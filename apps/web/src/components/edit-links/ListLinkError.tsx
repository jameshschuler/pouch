import { useRouter } from "@tanstack/react-router";
import { ErrorState } from "#/components/shared/ErrorState";

export function ListLinkError() {
	const router = useRouter();
	return (
		<ErrorState
			message="Couldn't open this link. Try again."
			onRetry={() => router.invalidate()}
		/>
	);
}

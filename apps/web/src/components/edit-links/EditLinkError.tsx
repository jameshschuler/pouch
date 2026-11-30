import { useRouter } from "@tanstack/react-router";
import { ErrorState } from "#/components/shared/ErrorState";

export function EditLinkError() {
	const router = useRouter();
	return (
		<ErrorState
			message="Couldn't open this edit link. Try again."
			onRetry={() => router.invalidate()}
		/>
	);
}

import { Navigate } from "@tanstack/react-router";
import { Skeleton } from "#/components/ui/skeleton";
import { useAuthUser } from "#/hooks/useAuthUser";
import { AccountDetails } from "./AccountDetails";
import { DangerZone } from "./DangerZone";

export function AccountPage() {
	const user = useAuthUser();

	if (user === undefined) {
		return (
			<output aria-label="Loading account" className="flex flex-col gap-6">
				<Skeleton className="h-7 w-32" />
				<Skeleton className="h-40 w-full" />
			</output>
		);
	}
	if (!user || user.is_anonymous) {
		return <Navigate to="/login" />;
	}

	return (
		<section className="flex flex-col gap-6">
			<h1 className="text-xl font-bold">Account</h1>
			<AccountDetails email={user.email ?? ""} />
			<DangerZone />
		</section>
	);
}

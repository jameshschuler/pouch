import { useQuery } from "@tanstack/react-query";
import { NameForm } from "#/components/members/NameForm";
import { ErrorState } from "#/components/shared/ErrorState";
import { Label } from "#/components/ui/label";
import { Skeleton } from "#/components/ui/skeleton";
import { meQuery } from "#/lib/queries";

export function AccountDetails({ email }: { email: string }) {
	const { data: me, error, isPending, refetch } = useQuery(meQuery);

	return (
		<div className="flex flex-col gap-4 rounded-lg border border-border bg-card p-4">
			<div className="flex min-w-0 flex-col gap-1">
				<p className="text-sm font-medium">Email</p>
				<p className="truncate text-muted-foreground">{email}</p>
			</div>
			<div className="flex flex-col gap-2">
				<Label htmlFor="account-name">Name</Label>
				{me ? (
					<NameForm id="account-name" name={me.displayName} />
				) : isPending ? (
					<Skeleton className="h-9 w-full" />
				) : (
					<ErrorState
						message={`Couldn't load your name: ${error?.message}`}
						onRetry={() => refetch()}
					/>
				)}
			</div>
		</div>
	);
}

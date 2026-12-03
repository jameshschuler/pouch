import { Link } from "@tanstack/react-router";
import { CircleUserIcon } from "lucide-react";
import { Button, buttonVariants } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuGroup,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { useAuthUser } from "#/hooks/useAuthUser";
import { useLogOut } from "#/hooks/useLogOut";

export function AccountMenu() {
	const user = useAuthUser();
	const logOut = useLogOut();

	if (user === undefined) {
		return null;
	}
	if (!user || user.is_anonymous) {
		return (
			<Link
				to="/login"
				className={buttonVariants({ variant: "ghost", size: "sm" })}
			>
				Log in
			</Link>
		);
	}

	return (
		<DropdownMenu>
			<DropdownMenuTrigger
				render={<Button variant="ghost" size="icon-sm" aria-label="Account" />}
			>
				<CircleUserIcon />
			</DropdownMenuTrigger>
			<DropdownMenuContent align="end" className="w-60">
				<DropdownMenuGroup>
					<DropdownMenuLabel className="truncate">
						{user.email}
					</DropdownMenuLabel>
					<DropdownMenuItem
						disabled={logOut.isPending}
						onClick={() => logOut.mutate()}
					>
						Log out
					</DropdownMenuItem>
				</DropdownMenuGroup>
			</DropdownMenuContent>
		</DropdownMenu>
	);
}

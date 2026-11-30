import { cn } from "cn";
import { DialogContent } from "#/components/ui/dialog";

export function SheetDialogContent({
	className,
	...props
}: React.ComponentProps<typeof DialogContent>) {
	return (
		<DialogContent
			className={cn(
				"inset-0 flex h-dvh max-w-none translate-x-0 translate-y-0 flex-col rounded-none pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))] sm:inset-auto sm:top-1/2 sm:left-1/2 sm:h-auto sm:max-h-[85dvh] sm:max-w-lg sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-lg sm:pb-4",
				className,
			)}
			{...props}
		/>
	);
}

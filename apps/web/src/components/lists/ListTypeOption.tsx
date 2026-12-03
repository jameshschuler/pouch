import { RadioGroupItem } from "#/components/ui/radio-group";
import type { ListType } from "#/types/api";
import { listTypes } from "./list-types";

export function ListTypeOption({ type }: { type: ListType }) {
	const { label, description } = listTypes[type];
	return (
		<label className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-card p-4 hover:bg-muted/50 has-data-checked:border-primary has-data-checked:bg-muted/50">
			<RadioGroupItem value={type} className="mt-0.5" />
			<span className="flex min-w-0 flex-col gap-0.5">
				<span className="text-base font-semibold">{label}</span>
				<span className="text-base text-muted-foreground">{description}</span>
			</span>
		</label>
	);
}

import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";

interface PriceFieldProps {
	value: string;
	currency: string;
	invalid: boolean;
	onChange: (value: string) => void;
}

export function PriceField({
	value,
	currency,
	invalid,
	onChange,
}: PriceFieldProps) {
	return (
		<div className="flex flex-col gap-2">
			<Label htmlFor="item-price">Price in {currency} (optional)</Label>
			<Input
				id="item-price"
				value={value}
				onChange={(event) => onChange(event.target.value)}
				placeholder="24.99"
				inputMode="decimal"
				autoComplete="off"
				aria-invalid={invalid}
				aria-describedby={invalid ? "item-price-error" : undefined}
				className="tabular-nums"
			/>
			{invalid && (
				<p id="item-price-error" className="text-base text-destructive">
					Enter a price like 24.99.
				</p>
			)}
		</div>
	);
}

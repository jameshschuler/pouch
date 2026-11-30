import { Input } from "#/components/ui/input";
import { withoutProtocol } from "#/lib/edit-links";
import { CopyLinkButton } from "./CopyLinkButton";

export function EditLinkField({ url }: { url: string }) {
	return (
		<div className="flex w-full min-w-0 items-center gap-2">
			<Input
				readOnly
				value={withoutProtocol(url)}
				aria-label="Your edit link"
				className="min-w-0 flex-1"
				onFocus={(event) => event.currentTarget.select()}
			/>
			<CopyLinkButton url={url} />
		</div>
	);
}

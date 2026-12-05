import { Notice } from "#/components/shared/Notice";
import { NameForm } from "./NameForm";

export function NamePrompt() {
	return (
		<Notice title="Add your name so others know who added what">
			<NameForm name={null} />
		</Notice>
	);
}

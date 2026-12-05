import { useEffect, useState } from "react";
import { saveDismissal, shouldNudge, storedDismissal } from "#/lib/nudge";
import { useAuthUser } from "./useAuthUser";

export function useSaveListsNudge(hasLists: boolean) {
	const user = useAuthUser();
	const [snoozed, setSnoozed] = useState(true);

	useEffect(() => {
		setSnoozed(!shouldNudge(storedDismissal(), new Date()));
	}, []);

	return {
		show: hasLists && user?.is_anonymous === true && !snoozed,
		dismiss: () => {
			saveDismissal(new Date());
			setSnoozed(true);
		},
	};
}

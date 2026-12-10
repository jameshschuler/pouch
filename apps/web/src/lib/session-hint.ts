const sessionKeyPattern = /^sb-.+-auth-token$/;

export function isSessionKey(key: string): boolean {
	return sessionKeyPattern.test(key);
}

// Runs in <head> before the page paints. A browser that already has a session is a returning
// visitor, so the server-rendered landing page stays hidden until React shows their lists.
export const sessionHintScript = `(function () {
	try {
		for (var i = 0; i < localStorage.length; i++) {
			if (${sessionKeyPattern}.test(localStorage.key(i))) {
				document.documentElement.dataset.session = "";
				return;
			}
		}
	} catch (e) {}
})();`;

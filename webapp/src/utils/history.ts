type BrowserHistory = {
    push(path: string): void;
    replace(location: {search: string}): void;
};

// The host exposes its router history to plugins as window.WebappUtils.browserHistory.
function hostHistory(): BrowserHistory | undefined {
    return (window as unknown as {WebappUtils?: {browserHistory?: BrowserHistory}}).WebappUtils?.browserHistory;
}

export function navigateTo(path: string) {
    const history = hostHistory();
    if (history) {
        history.push(path);
        return;
    }
    window.location.assign(path);
}

export function replaceSearch(search: string) {
    const history = hostHistory();
    if (history) {
        history.replace({search});
        return;
    }
    window.history.replaceState(window.history.state, '', search);
}

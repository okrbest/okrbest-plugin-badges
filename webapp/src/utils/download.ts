// Saving a file that came from an API call (specs/020-krw-settlement/research.md R11). A plain
// link would save the error body when the call fails.

// REVOKE_AFTER gives the browser time to start saving before the temporary address goes away.
const REVOKE_AFTER = 1000;

// filenameFrom reads the name in a Content-Disposition header, or answers fallback.
export function filenameFrom(disposition: string | null, fallback: string): string {
    const match = (/filename="([^"]+)"|filename=([^;\s]+)/).exec(disposition ?? '');
    return match?.[1] ?? match?.[2] ?? fallback;
}

export function saveFile(blob: Blob, filename: string): void {
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), REVOKE_AFTER);
}

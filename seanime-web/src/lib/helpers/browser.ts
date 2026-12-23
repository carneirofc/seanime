import copy from "copy-to-clipboard"

// Schemes that run or render content chosen by whoever wrote the link.
const UNSAFE_URL_SCHEMES = new Set(["javascript", "vbscript", "data", "file"])

/**
 * Whether a link that comes from an extension, a torrent site or a media source may be opened.
 * Player schemes such as `mpv://`, relative URLs and blobs created by the app are fine. A `javascript:` URL is not: it would
 * run in this page, with the user's session.
 */
export function isSafeUrlToOpen(url: string | null | undefined): url is string {
    if (!url) return false
    // Browsers ignore control characters and whitespace inside a scheme
    // biome-ignore lint/suspicious/noControlCharactersInRegex: they are what has to be removed
    const scheme = /^([a-z][a-z0-9+.-]*):/i.exec(url.replace(/[\u0000-\u0020\u007f-\u009f]/g, ""))?.[1]
    return !scheme || !UNSAFE_URL_SCHEMES.has(scheme.toLowerCase())
}

/**
 * Same as {@link isSafeUrlToOpen}, for links that can only be web pages.
 */
export function isWebUrl(url: string | null | undefined): url is string {
    if (!url) return false
    try {
        return ["http:", "https:"].includes(new URL(url).protocol)
    }
    catch {
        return false
    }
}

export function openTab(url: string) {
    if (!isSafeUrlToOpen(url)) return
    window.open(url, "_blank", "noopener,noreferrer")
}

export async function copyToClipboard(text: string) {
    copy(text)
}

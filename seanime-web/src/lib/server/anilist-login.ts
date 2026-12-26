import { getAnilistAuthorizeUrl } from "@/lib/server/config"

const LOGIN_STARTED_KEY = "sea-anilist-login-started-at"
const LOGIN_MAX_DURATION_MS = 15 * 60 * 1000

/**
 * AniList returns no `state` with an implicit grant, so this browser records that it asked for a
 * token. A callback nobody here asked for could sign the user in to someone else's account.
 */
export function markAnilistLoginStarted(): void {
    localStorage.setItem(LOGIN_STARTED_KEY, String(Date.now()))
}

export function startAnilistLogin(clientId?: string | null): string {
    markAnilistLoginStarted()
    return getAnilistAuthorizeUrl(clientId)
}

export function takeAnilistLoginStarted(): boolean {
    const startedAt = Number(localStorage.getItem(LOGIN_STARTED_KEY))
    localStorage.removeItem(LOGIN_STARTED_KEY)
    const age = Date.now() - startedAt
    return startedAt > 0 && age >= 0 && age < LOGIN_MAX_DURATION_MS
}

import { isAxiosError } from "axios"

/** Technical description of an error, for display below a readable message. */
export function getErrorDetails(error: unknown): string {
    if (isAxiosError(error)) {
        const data: unknown = error.response?.data
        if (typeof data === "object" && data !== null && "error" in data && typeof data.error === "string") return data.error
    }
    if (error instanceof Error) return error.message
    return typeof error === "string" ? error : ""
}

/**
 * Whether the requested media does not exist, as opposed to a request that failed.
 * The server answers both with a 500 and passes on what AniList said.
 */
export function isMediaNotFoundError(error: unknown): boolean {
    if (isAxiosError(error) && error.response?.status === 404) return true
    const details = getErrorDetails(error)
    return details.includes(`"networkErrors":{"code":404`) || details.includes("custom source does not exist")
}

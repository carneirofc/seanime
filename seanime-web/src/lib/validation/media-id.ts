import { z } from "zod"

/** Media ID in the address. An invalid one counts as missing, so the page can explain it instead of crashing. */
export const mediaIdParamSchema = z.coerce.number().int().positive().optional().catch(undefined)

/** Returns the `id` of the address, or `null` when it is missing or cannot be a media ID. */
export function getMediaIdParam(searchParams: URLSearchParams): string | null {
    const id = mediaIdParamSchema.parse(searchParams.get("id") ?? undefined)
    return id === undefined ? null : String(id)
}

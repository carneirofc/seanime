import type { AL_MediaFormat, AL_MediaSeason, AL_MediaSort, AL_MediaStatus } from "@/api/generated/types"
import type { AdvancedSearchParams } from "@/app/(main)/search/_lib/advanced-search.atoms"
import { z } from "zod"

// Coerced because the router parses values as JSON: "86" and "true" are not strings by the time they get here
const text = z.coerce.string().optional().catch(undefined)
const integer = z.coerce.number().int().optional().catch(undefined)

/** Filters of the search page in its address. Lists are separated by commas, and an invalid value is ignored. */
export const advancedSearchParamsSchema = z.object({
    title: text,
    type: z.enum(["anime", "manga"]).optional().catch(undefined),
    sorting: text,
    genre: text,
    tags: text,
    status: text,
    format: text,
    season: text,
    year: integer,
    minScore: integer,
    countryOfOrigin: text,
    isAdult: z.boolean().optional().catch(undefined),
})

function splitList<T extends string>(value: string | undefined): T[] | null {
    const items = value?.split(",").map(item => item.trim()).filter(Boolean) as T[] | undefined
    return items?.length ? items : null
}

/** Returns `null` when the address has no filters at all. */
export function parseAdvancedSearchParams(search: Record<string, unknown>): AdvancedSearchParams | null {
    const params = advancedSearchParamsSchema.parse(search)
    if (!Object.values(params).some(Boolean)) return null

    // Links to manga carry only the format
    const isMangaLink = params.format === "MANGA" && !params.type

    return {
        active: true,
        title: params.title || null,
        sorting: splitList<AL_MediaSort>(params.sorting),
        genre: splitList(params.genre),
        tags: splitList(params.tags),
        status: splitList<AL_MediaStatus>(params.status),
        format: isMangaLink ? null : (params.format as AL_MediaFormat) || null,
        season: (params.season as AL_MediaSeason) || null,
        year: params.year ? String(params.year) : null,
        minScore: params.minScore ? String(params.minScore) : null,
        isAdult: params.isAdult ?? false,
        countryOfOrigin: params.countryOfOrigin || null,
        type: isMangaLink ? "manga" : params.type ?? "anime",
    }
}

/** The type is always written, which tells the default list apart from an address without filters. */
export function toAdvancedSearchParams(params: AdvancedSearchParams): z.infer<typeof advancedSearchParamsSchema> {
    return {
        title: params.title || undefined,
        type: params.type,
        sorting: params.sorting?.filter(Boolean).join(",") || undefined,
        genre: params.genre?.join(",") || undefined,
        tags: params.tags?.join(",") || undefined,
        status: params.status?.filter(Boolean).join(",") || undefined,
        format: params.format || undefined,
        season: params.season || undefined,
        year: Number(params.year) || undefined,
        minScore: Number(params.minScore) || undefined,
        countryOfOrigin: params.countryOfOrigin || undefined,
        isAdult: params.isAdult || undefined,
    }
}

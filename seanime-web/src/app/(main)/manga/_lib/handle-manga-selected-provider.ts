import { useSeaQuery } from "@/api/client/requests"
import { API_ENDPOINTS } from "@/api/generated/endpoints"
import {
    ExtensionRepo_MangaProviderExtensionItem,
    Manga_MangaEntryPreference,
    Manga_MangaLatestChapterNumberItem,
    Manga_MangaPreferences,
    Nullish,
} from "@/api/generated/types"
import { useListMangaProviderExtensions } from "@/api/hooks/extensions.hooks"
import { useServerStatus } from "@/app/(main)/_hooks/use-server-status"
import { atomWithValidatedStorage } from "@/lib/validation/storage"
import { useQueryClient } from "@tanstack/react-query"
import { atom } from "jotai"
import { withImmer } from "jotai-immer"
import { useAtom, useAtomValue } from "jotai/react"
import sortBy from "lodash/sortBy"
import React from "react"
import { toast } from "sonner"
import { z } from "zod"
import { getActiveMangaFilters, MangaEntryFilters, mangaEntryFiltersRecordSchema } from "./manga-preferences"

export type { MangaEntryFilters } from "./manga-preferences"

/**
 * Stores the selected provider for each manga entry
 */
export const __manga_entryProviderAtom = atomWithValidatedStorage<Record<string, string>>(
    "sea-manga-entry-provider",
    z.record(z.string(), z.string()),
    {},
    { getOnInit: true },
)
export const __manga_preferencesHydratedAtom = atom(false)

type MangaPreferencePatch = {
    provider?: string
    filter?: {
        provider: string
        scanlators: string[]
        language: string
    }
}

function useSaveMangaPreference() {
    const { seaFetch } = useSeaQuery()
    const queryClient = useQueryClient()

    return React.useCallback(async (mediaId: string | number, patch: MangaPreferencePatch) => {
        try {
            const preference = await seaFetch<Manga_MangaEntryPreference>(
                API_ENDPOINTS.MANGA.PatchMangaPreference.endpoint.replace("{mediaId}", String(mediaId)),
                API_ENDPOINTS.MANGA.PatchMangaPreference.methods[0],
                patch,
            )
            if (preference) {
                queryClient.setQueryData<Manga_MangaPreferences>([API_ENDPOINTS.MANGA.GetMangaPreferences.key], current => ({
                    entries: {
                        ...(current?.entries ?? {}),
                        [Number(mediaId)]: preference,
                    },
                }))
            }
        }
        catch {
            toast.error("Could not save manga preference")
            await queryClient.invalidateQueries({ queryKey: [API_ENDPOINTS.MANGA.GetMangaPreferences.key] })
        }
    }, [queryClient, seaFetch])
}

// Key: "{mediaId}${providerId}"
// Value: { [filter]: string }
export const __manga_entryFiltersAtom = atomWithValidatedStorage<Record<string, MangaEntryFilters>>(
    "sea-manga-entry-filters",
    mangaEntryFiltersRecordSchema,
    {},
    { getOnInit: true },
)

/**
 * Returns the source of a series that has none yet: the default from the settings, or the first extension if no
 * default was chosen. A default that is not loaded is returned all the same, so that the chapter list names it.
 */
export function getDefaultMangaProvider(
    chosenDefault: string | undefined,
    extensions: Pick<ExtensionRepo_MangaProviderExtensionItem, "id">[] | undefined,
): { id: string | null, loaded: boolean } {
    if (chosenDefault) {
        return { id: chosenDefault, loaded: !!extensions?.some(n => n.id === chosenDefault) }
    }
    const firstExt = extensions?.find(n => n.id !== "local-manga") ?? extensions?.[0]
    return { id: firstExt?.id ?? null, loaded: !!firstExt }
}

/**
 * Returns a record of all stored manga providers
 */
export function useStoredMangaProviders(_extensions: ExtensionRepo_MangaProviderExtensionItem[] | undefined) {
    const savePreference = useSaveMangaPreference()

    const extensions = React.useMemo(() => {
        return _extensions?.toSorted((a, b) => a.name.localeCompare(b.name))
    }, [_extensions])

    const [storedProvider, setStoredProvider] = useAtom(__manga_entryProviderAtom)

    return {
        storedProviders: storedProvider,
        setStoredProvider: ({ mediaId, providerId }: { mediaId: string | number, providerId: string }) => {
            if (!mediaId) return
            setStoredProvider(prev => ({
                ...prev,
                [String(mediaId)]: providerId,
            }))
            savePreference(mediaId, { provider: providerId })
        },
        overwriteStoredProvidersWith: (providerId: string) => {
            const ext = extensions?.find(p => p.id === providerId)
            if (!ext) return
            const next = { ...storedProvider }
            const changedMediaIds: string[] = []
            for (const [mediaId, currentProvider] of Object.entries(next)) {
                if (currentProvider === providerId) continue
                next[mediaId] = providerId
                changedMediaIds.push(mediaId)
            }
            setStoredProvider(next)
            for (const mediaId of changedMediaIds) {
                void savePreference(mediaId, { provider: providerId })
            }
        },
        overwriteStoredProviders: (rec: Record<string, string>) => {
            setStoredProvider(rec)
            for (const [mediaId, providerId] of Object.entries(rec)) {
                void savePreference(mediaId, { provider: providerId })
            }
        },
    }
}

/**
 * - Get the manga provider for a specific manga entry
 * - Set the manga provider for a specific manga entry
 */
export function useSelectedMangaProvider(mId: Nullish<string | number>) {
    const serverStatus = useServerStatus()
    const { data: _extensions } = useListMangaProviderExtensions()
    const hydrated = useAtomValue(__manga_preferencesHydratedAtom)
    const savePreference = useSaveMangaPreference()

    const extensions = React.useMemo(() => {
        return _extensions?.toSorted((a, b) => a.name.localeCompare(b.name))
    }, [_extensions])

    const [storedProvider, setStoredProvider] = useAtom(__manga_entryProviderAtom)

    const defaultProvider = getDefaultMangaProvider(serverStatus?.settings?.manga?.defaultMangaProvider, extensions)

    React.useLayoutEffect(() => {
        if (!extensions || !serverStatus || !hydrated) return

        // No provider has been chosen yet for this manga
        // -> Save the default one, unless it is missing: the choice would outlive a change of the default
        if (!defaultProvider.id || !defaultProvider.loaded || storedProvider?.[String(mId)]) return

        const provider = defaultProvider.id
        setStoredProvider(prev => {
            return {
                ...prev,
                [String(mId)]: provider,
            }
        })
        if (mId) {
            void savePreference(mId, { provider })
        }
    }, [mId, storedProvider, extensions, serverStatus, hydrated, savePreference, setStoredProvider, defaultProvider.id, defaultProvider.loaded])

    // A chosen provider that is not loaded stays selected: its extension may only be disabled
    const selectedProvider = storedProvider?.[String(mId)] || (extensions ? defaultProvider.id : null)

    return {
        selectedExtension: extensions?.find(provider => provider.id === selectedProvider),
        selectedProvider,
        setSelectedProvider: ({ mId, provider }: { mId: Nullish<string | number>, provider: string }) => {
            if (!mId) return
            setStoredProvider(prev => {
                return {
                    ...prev,
                    [String(mId)]: provider,
                }
            })
            void savePreference(mId, { provider })
        },
    }
}

/**
 * This function takes in the manga id, the selected extension, the selected provider, the languages, the scanlators, and the isLoaded flag
 * It returns the stored filters for the manga entry
 * It also returns the functions to set the scanlators and the language
 */
export function useSelectedMangaFilters(
    mId: Nullish<string | number>,
    selectedExtension: Nullish<ExtensionRepo_MangaProviderExtensionItem>,
    selectedProvider: Nullish<string>,
    isLoaded: boolean,
) {

    const [storedFilters, setStoredFilters] = useAtom(withImmer(__manga_entryFiltersAtom))
    const hydrated = useAtomValue(__manga_preferencesHydratedAtom)
    const savePreference = useSaveMangaPreference()

    const key = `${String(mId)}$${selectedProvider}`

    React.useLayoutEffect(() => {
        if (!isLoaded || !hydrated) return

        const defaultFilters: MangaEntryFilters = {
            scanlators: [],
            language: "",
            sourceProvider: "",
        }

        if (!selectedProvider) {
            setStoredFilters(draft => {
                delete draft[key]
                return draft
            })
            return
        }

        // (Case 1) No filters have been chosen yet for this manga
        // -> Set the default filters
        if (!storedFilters[key] && (selectedExtension?.settings?.supportsMultiScanlator || selectedExtension?.settings?.supportsMultiLanguage)) {
            setStoredFilters(draft => {
                draft[key] = defaultFilters
                return
            })
        }

    }, [isLoaded, selectedExtension, selectedProvider, hydrated, key, setStoredFilters, storedFilters])


    return {
        selectedFilters: storedFilters[key] || { scanlators: [], language: "", sourceProvider: "" },
        setSelectedScanlator: ({ mId, scanlators }: { mId: Nullish<string | number>, scanlators: string[] }) => {
            if (!mId || !selectedProvider) return
            const language = storedFilters[key]?.language ?? ""
            setStoredFilters(draft => {
                draft[key] ??= { scanlators: [], language: "", sourceProvider: "" }
                draft[key]["scanlators"] = scanlators
                return
            })
            savePreference(mId, {
                filter: { provider: selectedProvider, scanlators, language },
            })
        },
        setSelectedLanguage: ({ mId, language }: { mId: Nullish<string | number>, language: string }) => {
            if (!mId || !selectedProvider) return
            const scanlators = storedFilters[key]?.scanlators ?? []
            setStoredFilters(draft => {
                draft[key] ??= { scanlators: [], language: "", sourceProvider: "" }
                draft[key]["language"] = language
                return
            })
            savePreference(mId, {
                filter: { provider: selectedProvider, scanlators, language },
            })
        },
        // Fork addition: sourceProvider is client-side only, so it is not sent to savePreference.
        setSelectedSourceProvider: ({ mId, sourceProvider }: { mId: Nullish<string | number>, sourceProvider: string }) => {
            if (!mId || !selectedProvider) return
            setStoredFilters(draft => {
                draft[key] ??= { scanlators: [], language: "", sourceProvider: "" }
                draft[key]["sourceProvider"] = sourceProvider
                return
            })
        },
    }
}

export function useStoredMangaFilters(_extensions: ExtensionRepo_MangaProviderExtensionItem[] | undefined,
    selectedProviders: Record<string, string>,
) {
    const [_storedFilters] = useAtom(withImmer(__manga_entryFiltersAtom))

    const storedFilters = React.useMemo(() => {
        return getActiveMangaFilters(_storedFilters, selectedProviders, _extensions)
    }, [_storedFilters, _extensions, selectedProviders])

    return {
        storedFilters,
    }
}

export function getChapterScanlatorValues(scanlator: string | null | undefined): string[] {
    if (!scanlator) return []

    return Array.from(new Set(
        scanlator
            .split(",")
            .map(value => value.trim())
            .filter(Boolean),
    ))
}

export function chapterMatchesScanlator(scanlator: string | null | undefined, selectedScanlator: string): boolean {
    const normalizedSelection = selectedScanlator.trim()
    if (!normalizedSelection) return true
    if ((scanlator || "").trim() === normalizedSelection) return true

    return getChapterScanlatorValues(scanlator).includes(normalizedSelection)
}

export function getMangaEntryLatestChapterNumber(
    mangaId: string | number,
    latestChapterNumbers: Record<number, Manga_MangaLatestChapterNumberItem[]>,
    storedProviders: Record<string, string>,
    storedFilters: Record<string, MangaEntryFilters>,
) {
    const provider = storedProviders[String(mangaId)]
    const filters = storedFilters?.[String(mangaId)]

    if (!provider) return null

    const mangaLatestChapterNumbers = latestChapterNumbers[Number(mangaId)]?.filter?.(item => {
        return item.provider === provider
    })

    let found: Manga_MangaLatestChapterNumberItem | null | undefined = null

    // If filters are set for this manga
    if (!!filters) {
        const preferredScanlator = filters.scanlators[0] || ""
        const preferredLanguage = filters.language || ""
        const preferredSourceProvider = filters.sourceProvider || ""

        const findHighest = (
            sourceProvider: string,
            scanlator: string,
            language: string,
        ) => {
            const entries = mangaLatestChapterNumbers?.filter(item => {
                if (!!sourceProvider && item.sourceProvider !== sourceProvider) return false
                if (!!scanlator && !chapterMatchesScanlator(item.scanlator, scanlator)) return false
                if (!!language && item.language !== language) return false
                return true
            }) ?? []

            return sortBy(entries, "number").reverse()[0]
        }

        found = findHighest(preferredSourceProvider, preferredScanlator, preferredLanguage)
            || findHighest(preferredSourceProvider, "", preferredLanguage)
            || findHighest(preferredSourceProvider, preferredScanlator, "")
            || findHighest("", preferredScanlator, preferredLanguage)
            || findHighest("", "", preferredLanguage)
            || findHighest("", preferredScanlator, "")
            || findHighest(preferredSourceProvider, "", "")
    }

    // If no filters are set or no entry is found for the filters, get the highest chapter number
    if (!found) {
        // Get the highest chapter number from any
        const highestChapterNumber = mangaLatestChapterNumbers?.reduce((max, item) => {
            return Math.max(max, item.number)
        }, 0)
        found = {
            provider: provider,
            sourceProvider: "",
            language: "",
            scanlator: "",
            number: highestChapterNumber || 0,
        }
    }

    return found?.number

}

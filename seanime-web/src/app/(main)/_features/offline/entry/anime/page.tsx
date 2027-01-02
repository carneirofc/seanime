import { useGetAnimeEntry } from "@/api/hooks/anime_entries.hooks"
import { MediaEntryError } from "@/app/(main)/_features/media/_components/media-entry-error"
import { MediaEntryPageLoadingDisplay } from "@/app/(main)/_features/media/_components/media-entry-page-loading-display"
import { OfflineMetaSection } from "@/app/(main)/_features/offline/entry/_components/offline-meta-section"
import { EpisodeSection } from "@/app/(main)/entry/_containers/episode-list/episode-section"
import { PageWrapper } from "@/components/shared/page-wrapper"
import { usePathname } from "@/lib/navigation"
import { useSearchParams } from "@/lib/navigation"
import { getMediaIdParam } from "@/lib/validation/media-id"
import React from "react"

export default function Page() {
    const mediaId = getMediaIdParam(useSearchParams())
    const pathname = usePathname()

    const { data: animeEntry, isLoading: animeEntryLoading, error: animeEntryError, refetch: refetchAnimeEntry } = useGetAnimeEntry(mediaId)

    if (animeEntryLoading) return <MediaEntryPageLoadingDisplay />
    if (!animeEntry) {
        // The location changes before the page unmounts
        if (!pathname.startsWith("/offline/entry/anime")) return null
        return <MediaEntryError type="anime" mediaId={mediaId} error={animeEntryError} onRetry={refetchAnimeEntry} homeHref="/offline" />
    }

    return (
        <>
            <OfflineMetaSection type="anime" entry={animeEntry} />
            <PageWrapper
                className="p-4 relative"
                data-media={JSON.stringify(animeEntry.media)}
                data-anime-entry-list-data={JSON.stringify(animeEntry.listData)}
            >
                <EpisodeSection
                    entry={animeEntry}
                    details={undefined}
                    bottomSection={<></>}
                />
            </PageWrapper>
        </>
    )

}

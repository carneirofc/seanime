import { useGetMangaEntry } from "@/api/hooks/manga.hooks"
import { MediaEntryError } from "@/app/(main)/_features/media/_components/media-entry-error"
import { MediaEntryPageLoadingDisplay } from "@/app/(main)/_features/media/_components/media-entry-page-loading-display"
import { OfflineMetaSection } from "@/app/(main)/_features/offline/entry/_components/offline-meta-section"
import { OfflineChapterList } from "@/app/(main)/_features/offline/entry/manga/_components/offline-chapter-list"
import { PageWrapper } from "@/components/shared/page-wrapper"
import { usePathname } from "@/lib/navigation"
import { useSearchParams } from "@/lib/navigation"
import { getMediaIdParam } from "@/lib/validation/media-id"
import React from "react"

export default function Page() {
    const mediaId = getMediaIdParam(useSearchParams())
    const pathname = usePathname()

    const { data: mangaEntry, isLoading: mangaEntryLoading, error: mangaEntryError, refetch: refetchMangaEntry } = useGetMangaEntry(mediaId)

    if (mangaEntryLoading) return <MediaEntryPageLoadingDisplay />
    if (!mangaEntry) {
        // The location changes before the page unmounts
        if (!pathname.startsWith("/offline/entry/manga")) return null
        return <MediaEntryError type="manga" mediaId={mediaId} error={mangaEntryError} onRetry={refetchMangaEntry} homeHref="/offline" />
    }

    return (
        <>
            <OfflineMetaSection type="manga" entry={mangaEntry} />
            <PageWrapper className="p-4 space-y-6">

                <h2>Chapters</h2>

                <OfflineChapterList entry={mangaEntry} />
            </PageWrapper>
        </>
    )

}

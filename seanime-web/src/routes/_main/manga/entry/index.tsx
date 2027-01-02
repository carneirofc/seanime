import { MediaEntryPageLoadingDisplay } from "@/app/(main)/_features/media/_components/media-entry-page-loading-display"
import { mediaIdParamSchema } from "@/lib/validation/media-id"
import { createFileRoute } from "@tanstack/react-router"
import { z } from "zod"

const searchSchema = z.object({
    id: mediaIdParamSchema,
})

export const Route = createFileRoute("/_main/manga/entry/")({
    validateSearch: searchSchema,
    pendingComponent: MediaEntryPageLoadingDisplay,
    pendingMs: 0,
})

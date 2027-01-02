import { mediaIdParamSchema } from "@/lib/validation/media-id"
import { createFileRoute } from "@tanstack/react-router"
import { z } from "zod"

const searchSchema = z.object({
    id: mediaIdParamSchema,
})

export const Route = createFileRoute("/_main/offline/entry/manga/")({
    validateSearch: searchSchema,
})
